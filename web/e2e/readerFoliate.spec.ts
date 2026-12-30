// Build two synthetic entry points through Vite and embed the trial in a
// disposable Go binary. Neither entry is imported by the application.
import { expect, test } from "@playwright/test";
import { execFileSync, spawn, type ChildProcess } from "node:child_process";
import { mkdirSync, mkdtempSync, readdirSync, rmSync, statSync, writeFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const web = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const repo = path.dirname(web);
const address = "127.0.0.1:18172";
const origin = "http://" + address;
let work: string, server: ChildProcess;
const bundleBytes: number[] = [];

function entry(trial: boolean) {
  return `
    import React, {useState} from 'react';
    import {createRoot} from 'react-dom/client';
    import './styles.css';
    import {ReaderFrame} from './reader/ReaderFrame';
    import {plainRenderer} from './reader/PlainRenderer';
    ${trial ? "import {foliateTrial, locationRange, rangeLocation} from './reader/foliateAdapter'" : ""}
    const text = ["語😀Я", "", "<script>window.executed=true</script><img src='/trap'>",
      ...Array.from({length:140}, (_,i)=>"Текст 日本語 "+i+" 字".repeat(40))].join("\\n");
    const section = Object.freeze({editionId:"test", provider:"local", sourceId:"source", chapter:3,
      revision:"a".repeat(64), sourceSha256:"b".repeat(64), text});
    const options = {plain:plainRenderer, ${trial ? 'paginated:foliateTrial("paginated"), scrolled:foliateTrial("scrolled",true)' : ''}};
    window.probe={changes:0, literal:()=>Array.from(document.querySelectorAll("article p"),p=>p.textContent).join("\\n")===text};
    ${trial ? `window.probe.roundTrip=()=>{
      const pos={paragraph:0,offset:2};
      return rangeLocation(locationRange(document,text,pos))
    };` : ""}
    function Demo(){
      const [mode,setMode]=useState('plain');
      const Component=options[mode].Component;
      return <><nav>{Object.keys(options).map(name=>
        <button key={name} onClick={()=>setMode(name)}>{name}</button>)}</nav>
        <ReaderFrame>{settings=><Component key={mode} section={section} settings={settings}
          location={{paragraph:0,offset:2}} onLocationChange={()=>window.probe.changes++}/>}</ReaderFrame></>;
    }
    createRoot(document.getElementById('root')).render(<Demo/>);
  `;
}

function buildFixture(dist: string, trial: boolean) {
  // Resolve the virtual entry relative to web/src. All other modules use
  // the checked-in production build config, including the real reader.
  const script = `
    import {build} from 'vite';
    await build({logLevel:"error",build:{outDir:${JSON.stringify(dist)}},
      plugins:[{name:"test-entry",enforce:"pre",
        load(id){if(id.endsWith("/src/main.tsx"))return ${JSON.stringify(entry(trial))};}}]});
  `;
  execFileSync(process.execPath, ["--input-type=module", "-e", script], { cwd: web });
  const files = readdirSync(dist, { recursive: true, withFileTypes: true }).filter(f => f.isFile())
    .map(f => path.join(f.parentPath, f.name));
  bundleBytes.push(files.reduce((sum, file) => sum + statSync(file).size, 0));
  return files;
}

test.beforeAll(async ({ request }) => {
  test.setTimeout(150_000);
  const parent = path.join(repo, "tmp/apk");
  mkdirSync(parent, { recursive: true });
  work = mkdtempSync(path.join(parent, "qualify-"));
  const dist = path.join(work, "trial");
  const overlay = path.join(work, "overlay.json");
  const bin = path.join(work, "media-core");
  const state = path.join(work, "state");
  buildFixture(path.join(work, "plain"), false);
  const Replace: Record<string, string> = {};
  for (const file of buildFixture(dist, true)) {
    Replace[path.join(repo, "internal/webassets/dist", path.relative(dist, file))] = file;
  }
  writeFileSync(overlay, JSON.stringify({ Replace }));
  execFileSync("go", ["build", "-overlay", overlay, "-o", bin, "./cmd/media-core"], { cwd: repo });
  const env = { PATH: process.env.PATH, HOME: work };
  execFileSync(bin, ["init", "--state-dir", state], { cwd: work, env });
  server = spawn(bin, ["serve", "--state-dir", state, "--listen", address], { cwd: work, env, stdio: "ignore" });
  await expect.poll(async () => {
    try { return (await request.get(origin)).status() } catch { return 0 }
  }).toBe(200);
});

test.afterAll(async () => {
  if (server && server.exitCode === null && server.signalCode === null) {
    await new Promise<void>(resolve => {
      server.once("exit", () => resolve());
      server.kill("SIGTERM");
    });
  }
  if (work) rmSync(work, { recursive: true, force: true });
});

test.use({ hasTouch: true, viewport: { width: 360, height: 740 } });
test("packaged policy rejects Foliate styles and leaves readable pinned text", async ({ page, browser }) => {
  const requests: string[] = [];
  const errors: string[] = [];
  page.on("pageerror", err => errors.push(err.name));
  await page.route("**/*", async route => {
    const url = new URL(route.request().url());
    requests.push(url.origin === origin && (url.pathname === "/" || url.pathname.startsWith("/assets/")) ? "asset" : "unexpected");
    if (requests.at(-1) === "unexpected") await route.abort();
    else await route.continue();
  });
  await page.addInitScript(() => {
    const info = { policy: [] as string[], modes: [] as string[] };
    (window as any).stats = info;
    document.addEventListener("securitypolicyviolation", e => info.policy.push(e.effectiveDirective));
    new MutationObserver(records => {
      for (const r of records) for (const el of r.addedNodes) {
        if (el instanceof Element && el.localName === "foliate-paginator")
          info.modes.push(el.getAttribute("flow")!);
      }
    }).observe(document, { childList: true, subtree: true });
  });
  const cdp = await page.context().newCDPSession(page);
  const heap = async () => {
    await cdp.send("HeapProfiler.collectGarbage");
    return Math.round((await cdp.send("Runtime.getHeapUsage")).usedSize / 1024);
  };
  const response = await page.goto(origin);
  expect(response?.headers()["content-security-policy"]).toBe("default-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'");
  const article = page.locator("article[data-renderer=plain]");
  const check = async () => {
    await expect(article).toBeVisible();
    await expect(article).toHaveAttribute("data-theme", "dark");
    expect(await page.evaluate(() => (window as any).probe.literal() && !(window as any).executed)).toBe(true);
    await expect(article.locator("script,img,iframe")).toHaveCount(0);
    expect(await page.evaluate(() => (window as any).probe.roundTrip())).toEqual({ paragraph: 0, offset: 2 });
  };
  await check();
  const plainMs = await page.evaluate(() => Math.round(performance.now()));
  const initial = requests.length;
  const heaps = [await heap()];
  const times: number[] = [];
  for (let i = 0; i < 6; i++) {
    const mode = i % 2 ? "scrolled" : "paginated";
    const button = page.getByRole("button", { name: mode, exact: true });
    await button.scrollIntoViewIfNeeded();
    const start = await page.evaluate(() => performance.now());
    if (i % 2) await button.tap(); else await button.press("Enter");
    await expect(page.locator("[data-fallback=policy]")).toBeVisible();
    times.push(await page.evaluate(t => Math.round(performance.now() - t), start));
    await check();
    await expect(page.locator("foliate-paginator")).toHaveCount(0);
    if (i === 0) expect(await page.evaluate(() => (window as any).probe.changes)).toBe(0);
    await page.setViewportSize(i % 2 ? { width: 360, height: 740 } : { width: 900, height: 520 });
    await check();
    await page.getByRole("button", { name: "plain", exact: true }).tap();
    await expect(page.locator("[data-fallback]")).toHaveCount(0);
    if (i % 2) heaps.push(await heap());
  }
  await page.keyboard.press("PageDown");
  await expect.poll(() => page.evaluate(() => scrollY)).toBeGreaterThan(0);
  const stats = await page.evaluate(() => (window as any).stats);
  console.log(JSON.stringify({
    browser: browser.version(), bundleBytes, initial, requests: requests.length,
    plainMs, attemptMs: times, heapKiB: heaps, modes: stats.modes, policy: stats.policy
  }));
  expect(stats.modes).toEqual(["paginated", "scrolled", "paginated", "scrolled", "paginated", "scrolled"]);
  expect(stats.policy).toContain("style-src-elem");
  expect(requests).not.toContain("unexpected");
  expect(requests.length - initial).toBeLessThanOrEqual(1);
  expect(heaps.at(-1)! - heaps[1]).toBeLessThan(2048);
  expect(errors).toEqual([]);
});

test("cancel pending local module load without mounting a stale reader", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", error => errors.push(error.name));
  let release!: () => void;
  const pending = new Promise<void>(resolve => { release = resolve; });
  let requested!: () => void;
  const started = new Promise<void>(resolve => { requested = resolve; });
  await page.route("**/assets/paginator-*.js", async route => {
    requested();
    await pending;
    await route.continue();
  });
  await page.goto(origin);
  const plain = page.getByRole("button", { name: "plain", exact: true });
  await page.getByRole("button", { name: "paginated" }).tap();
  await started;
  await plain.tap();
  await expect(page.locator("article[data-renderer=plain]")).toBeVisible();
  const response = page.waitForResponse("**/assets/paginator-*.js");
  release();
  await response;
  await page.waitForFunction(() => !!customElements.get("foliate-paginator"));
  await page.evaluate(() => new Promise(resolve => requestAnimationFrame(resolve)));
  await expect(page.locator("foliate-paginator,[data-fallback]")).toHaveCount(0);
  expect(await page.evaluate(() => (window as any).probe.literal())).toBe(true);
  expect(await page.evaluate(() => (window as any).probe.changes)).toBe(0);
  expect(errors).toEqual([]);
});
