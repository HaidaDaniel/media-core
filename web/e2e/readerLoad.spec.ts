// Build the production SPA into an overlay, leaving tracked webassets alone.
// Only the disposable server and its inbox see this synthetic book.
import { expect, test, type Page } from "@playwright/test";
import { execFileSync, spawn, type ChildProcess } from "node:child_process";
import { mkdirSync, mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync } from "node:fs";
import { createServer } from "node:net";
import { tmpdir } from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";

const web = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const repo = path.dirname(web);
let origin: string, address: string;
let workDir: string, library: string, secret: string, workID: string, edition: string;
let server: ChildProcess;

test.beforeAll(async ({ request }) => {
  test.setTimeout(180_000);
  workDir = mkdtempSync(path.join(tmpdir(), "media-load-"));
  const bin = path.join(workDir, "media-core");
  const dist = path.join(workDir, "dist");
  const overlay = path.join(workDir, "overlay.json");
  const state = path.join(workDir, "state");
  library = path.join(workDir, "library");
  execFileSync("pnpm", ["exec", "vite", "build", "--outDir", dist], { cwd: web });
  const Replace: Record<string, string> = {};
  for (const file of readdirSync(dist, { recursive: true, withFileTypes: true })) {
    if (!file.isFile()) continue;
    const name = path.join(file.parentPath, file.name);
    Replace[path.join(repo, "internal/webassets/dist", path.relative(dist, name))] = name;
  }
  writeFileSync(overlay, JSON.stringify({ Replace }));
  execFileSync("go", ["build", "-overlay", overlay, "-o", bin, "./cmd/media-core"], { cwd: repo });
  execFileSync(bin, ["init", "--state-dir", state]);
  execFileSync(bin, ["owner", "generate", "--state-dir", state]);
  secret = readFileSync(path.join(state, "owner-secret")).toString("hex");
  const book = path.join(library, "inbox", "book");
  mkdirSync(book, { recursive: true });
  writeFileSync(path.join(book, "0001.txt"), "Вступление");
  writeFileSync(path.join(book, "0002.txt"), Array.from({length: 161}, (_, n) =>
    "Абзац " + n + ". " + "Тихий вечер 山の夜 😀. ".repeat(n === 80 ? 150 : 6)).join("\n"));
  for(let n=3;n<=3000;n++){
    writeFileSync(path.join(book, String(n).padStart(4,"0")+".txt"),"Глава "+n+" · 本 😀");
  }
  const socket = createServer();
  await new Promise<void>((resolve, reject) => {
    socket.once("error", reject);
    socket.listen(0, "127.0.0.1", resolve);
  });
  const addr = socket.address();
  if (!addr || typeof addr === "string") throw new Error("No local reader address");
  address = "127.0.0.1:" + addr.port;
  origin = "http://" + address;
  await new Promise<void>(resolve => socket.close(() => resolve()));
  server = spawn(bin, ["serve", "--state-dir", state, "--listen", address], {
    cwd: workDir, env: { ...process.env, MEDIA_CORE_LIBRARY_ROOT: library }, stdio: "ignore",
  });
  await expect.poll(async () => {
    try { return (await request.get(origin + "/api/v1/library-browser/status")).status(); }
    catch { return 0; }
  }, { timeout: 15000 }).toBe(401);
  const post = async (route: string, data: unknown, csrf = "") => {
    const response = await request.post(origin + "/api/v1/" + route, {
      headers: { Origin: origin, "X-CSRF-Token": csrf }, data,
    });
    const result = await response.json();
    if (!result.ok) throw new Error(route + " " + result.error.code);
    return result.data;
  };
  const { csrf_token } = await post("session", { owner_secret: secret });
  const title = "Окно";
  const created = await post("works", {
    request_id: "reader-create", titles: [{ text: title, language: "ru", kind: "original", preferred: true, provenance: "manual" }],
    kind: "web_novel", language: "ru",
  }, csrf_token);
  workID = created.work_id;
  edition = created.edition_id;
  const source = { provider: "narou", source_id: "n1234a", language: "ru", title };
  await post("library-browser/sources", { ...source, edition_id: edition }, csrf_token);
  const preview = await post("library-browser/import-preview", {
    provider: source.provider, source_id: source.source_id, name: "book",
  }, csrf_token);
  expect(preview.edition_id).toBe(edition);
  const imported = await post("library-browser/import", { ...source, name: "book", edition_id: edition,
    base_revision: preview.base_revision, preview_id: preview.preview_id }, csrf_token);
  expect(imported.chapters).toBe(3000);
});

test.afterAll(async () => {
  if (server && server.exitCode === null) {
    await new Promise<void>((resolve) => {
      server.once("exit", () => resolve());
      server.kill("SIGTERM");
    });
  }
  if (workDir) rmSync(workDir, { recursive: true, force: true });
});

async function login(page: Page) {
  await page.getByLabel("Owner secret").fill(secret);
  await page.getByRole("button", { name: /sign in/i }).click();
}

test.use({ viewport: { width: 390, height: 844 }, hasTouch: true });

async function openWork(page: Page) {
  await page.goto(origin + "/login");
  await login(page);
  await page.waitForURL(origin + "/");
  await page.goto(origin + "/works/" + workID);
}

async function move(page: Page, index: number) {
  const target = page.locator('[data-paragraph-index="' + index + '"]');
  const top = await target.evaluate((el, middle) => {
    const box = el.getBoundingClientRect();
    return box.top + (middle ? box.height / 2 : 0);
  }, index === 80);
  await page.mouse.move(180, 420);
  await page.mouse.wheel(0, Math.round(top - 25));
  await expect(target).toBeInViewport();
}

test("bounded keyboard reads and recovery in a 3000 chapter book", async ({page,browser}) => {
  test.setTimeout(180_000);
  await openWork(page);
  const endpoint = origin + "/api/v1/library-browser/editions/" + edition + "/reading-anchor";
  const status = async (p:Page) => (await (await p.request.get(endpoint)).json()).data;
  await page.getByRole("link", { name: /Читать на русском/ }).click();
  const heading = (n:number) => page.getByRole("heading",{name:"Chapter "+n,exact:true});
  await expect(heading(1)).toBeFocused();
  const version = page.url();
  const failed = page.waitForRequest(req => req.url().includes("/reader/") && req.url().includes("page=2"));
  await page.route("**/reader/**", route => route.abort(), {times:1});
  await page.getByText("Table of contents",{exact:true}).click();
  const next = page.getByRole("button",{name:"Next page"});
  await next.press("Enter");
  await failed;
  await expect(page.getByRole("alert")).toContainText("Chapter unavailable");
  const retry = page.waitForResponse(r => r.url().includes("/reader/") && r.url().includes("page=2"));
  await page.getByRole("button",{name:"Retry"}).press("Enter");
  const toc = await retry;
  const tocBody = await toc.body();
  const entries = (await toc.json()).data;
  expect(entries.page).toBe(2);
  expect(entries.total).toBe(3000);
  expect(entries.toc).toHaveLength(50);
  expect(entries.text).toBeUndefined();
  expect(tocBody.length).toBeLessThan(8192);
  await expect(page.getByRole("link",{name:/^Chapter 51\b/})).toBeVisible();
  await expect(page).toHaveURL(version);
  await page.getByText("Table of contents",{exact:true}).click();
  await heading(1).focus();
  const samples: {ms:number; bytes:number; chapter:number}[] = [];
  let extraMs = 0;
  await page.route("**/reader/**", async route => {
    const start = performance.now();
    const response = await route.fetch();
    const body = await response.body();
    const data = JSON.parse(body.toString()).data;
    expect(data.total).toBe(3000);
    expect(data.toc.length).toBeLessThanOrEqual(50);
    expect(body.length).toBeLessThan(128*1024);
    if (extraMs) await new Promise(resolve => setTimeout(resolve,extraMs));
    samples.push({ms:performance.now()-start,bytes:body.length,chapter:data.chapter});
    await route.fulfill({response});
  });
  const measure = async (delay:number) => {
    extraMs=delay;
    samples.length=0;
    for (let i=0; i<20; ++i) {
      const chapter=i%2===0?2:1;
      await page.keyboard.press(chapter===2?"ArrowRight":"ArrowLeft");
      await expect(heading(chapter)).toBeFocused();
      await expect(page.getByRole("article")).toBeVisible();
      expect(samples).toHaveLength(i+1);
      expect(samples[i].chapter).toBe(chapter);
    }
    const times=samples.map(x=>x.ms).sort((a,b)=>a-b);
    return {count:samples.length, bytes:samples.reduce((a,x)=>a+x.bytes,0),
      max:Math.max(...samples.map(x=>x.bytes)),p95:Math.round(times[Math.ceil(.95*times.length)-1])};
  };
  const baseline=await measure(0), delayed=await measure(80);
  expect(delayed.bytes).toBe(baseline.bytes);
  expect(delayed.p95).toBeGreaterThanOrEqual(75);
  console.log("Reader load", JSON.stringify({browser:browser.version(),viewport:page.viewportSize(),
    tocBytes:tocBody.length,baseline,delayed}));
  await page.keyboard.press("ArrowRight");
  const paragraph = (p:Page) => p.locator('[data-paragraph-index="80"]');
  await expect(paragraph(page)).toHaveCount(1);
  await move(page,80);
  await expect.poll(async () => (await status(page)).anchor?.paragraph).toBe(80);
  const saved=await status(page);
  expect(saved.anchor.chapter).toBe(2);
  expect(saved.anchor.offset).toBeGreaterThan(500);
  await expect(page.getByText("Позиция сохранена",{exact:true})).toBeVisible();

  // A fresh login revokes the earlier session. A stale reader must
  // never overwrite the saved point, even with the old revision in hand.
  const second=await browser.newPage({viewport:{width:1080,height:800}});
  try {
    await openWork(second);
    await second.getByRole("link",{name:/Продолжить/}).click();
    await expect(paragraph(second)).toBeInViewport();
    const denied=page.waitForResponse(r=>r.url().endsWith("/reading-anchor")&&r.request().method()==="POST");
    await move(page,110);
    expect([401,403]).toContain((await denied).status());
    await expect(page.getByText(/Сохранение не подтверждено|Позиция недоступна/)).toBeVisible();
    expect(await status(second)).toEqual(saved);
    await page.close();
  } finally {await second.close();}

  await new Promise<void>(resolve => {
    server.once("exit", () => resolve());
    server.kill("SIGTERM");
  });
  server=spawn(path.join(workDir,"media-core"),["serve","--state-dir",path.join(workDir,"state"),"--listen",address],
    {cwd:workDir,env:{...process.env,MEDIA_CORE_LIBRARY_ROOT:library},stdio:"ignore"});
  const fresh=await browser.newPage({viewport:{width:390,height:844},hasTouch:true});
  try{
    await expect.poll(async ()=>{
      try{return (await fresh.request.get(endpoint)).status();}catch{return 0;}
    }).toBe(401);
    await openWork(fresh);
    await fresh.evaluate(()=>localStorage.setItem("media-core.reader.appearance.v1",JSON.stringify({size:1.75})));
    await fresh.getByRole("link",{name:/Продолжить/}).click();
    await expect(paragraph(fresh)).toBeInViewport();
    await expect(fresh.getByRole("article")).toHaveCSS("font-size","28px");
    const top=await paragraph(fresh).evaluate((el,offset)=>{
      const text=el.firstChild as Text;
      const n=Array.from(text.data).slice(0,offset).join("").length;
      const range=document.createRange();
      range.setStart(text,n);
      range.setEnd(text,n+1);
      return range.getBoundingClientRect().top;
    },saved.anchor.offset);
    expect(top).toBeGreaterThanOrEqual(32);
    expect(top).toBeLessThan(160);
    expect(await status(fresh)).toEqual(saved);
    console.log("Reader restart", JSON.stringify({paragraph:saved.anchor.paragraph,offset:saved.anchor.offset,top}));
  } finally {await fresh.close();}
});
