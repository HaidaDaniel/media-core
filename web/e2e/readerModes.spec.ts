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
  workDir = mkdtempSync(path.join(tmpdir(), "media-modes-"));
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
    "Абзац " + n + ". " + "Тихий вечер 山の夜 😀. ".repeat(n === 80 || n === 160 ? 150 : 6)).join("\n"));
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

test("page the same verified passage and return to scroll without synthetic saves", async ({page,browser})=>{
  const modules:string[]=[];
  const saves:string[]=[];
  page.on("request",r=>{
    if(r.url().includes("PagedText")) modules.push(r.url());
    if(r.url().endsWith("/reading-anchor") && r.method()==="POST") saves.push(r.postDataJSON().request_id);
  });
  console.log("Reading modes",browser.version(),page.viewportSize());
  await openWork(page);
  await page.getByRole("link",{name:/Читать на русском/}).click();
  await page.getByRole("link",{name:"Next chapter"}).click();
  await move(page,80);
  await expect(page.getByText("Позиция сохранена",{exact:true})).toBeVisible();
  expect(modules).toHaveLength(0);
  expect(saves).toHaveLength(1);
  await page.getByRole("button",{name:"Страницы",exact:true}).tap({timeout:2000});
  const endpoint=origin+"/api/v1/library-browser/editions/"+edition+"/reading-anchor";
  const status=async ()=>(await (await page.request.get(endpoint)).json()).data;
  const original=await status();
  const article=page.getByRole("article");
  const visible=async (anchor:{paragraph:number;offset:number})=>article.evaluate((book,a)=>{
    const node=book.children[a.paragraph].firstChild as Text;
    const n=Array.from(node.data).slice(0,a.offset).join("").length;
    const range=document.createRange();
    range.setStart(node,n);
    range.setEnd(node,n+1);
    const rect=range.getBoundingClientRect(),box=book.getBoundingClientRect();
    return rect.left>=box.left-1 && rect.left<box.right && rect.top>=0 && rect.top<innerHeight;
  },anchor);
  await expect(article).toHaveAttribute("data-renderer","pages");
  await expect.poll(()=>visible(original.anchor)).toBe(true);
  expect(modules).toHaveLength(1);
  await page.setViewportSize({width:844,height:390});
  await expect.poll(()=>visible(original.anchor)).toBe(true);
  await page.setViewportSize({width:360,height:740});
  await expect.poll(()=>visible(original.anchor)).toBe(true);
  await page.getByRole("button",{name:"Прокрутка",exact:true}).tap();
  await expect(article).toHaveAttribute("data-renderer","plain");
  await expect.poll(()=>visible(original.anchor)).toBe(true);
  await page.waitForTimeout(550);
  expect(saves).toHaveLength(1);
  await page.getByRole("button",{name:"Страницы",exact:true}).tap();
  await expect(article).toHaveAttribute("data-renderer","pages");
  await article.focus();
  await page.keyboard.press("ArrowRight");
  await expect.poll(async ()=>(await status()).revision).toBe(original.revision+1);
  const next=await status();
  expect(next.anchor.chapter).toBe(2);
  expect(next.anchor.paragraph).toBe(80);
  expect(next.anchor.offset).toBeGreaterThan(original.anchor.offset);
  await page.getByRole("button",{name:"Следующая страница"}).tap();
  await expect.poll(async ()=>(await status()).revision).toBe(next.revision+1);
  const end=await status();
  await page.reload();
  await expect(article).toHaveAttribute("data-renderer","pages");
  await expect.poll(()=>visible(end.anchor)).toBe(true);
  await page.waitForTimeout(600);
  expect(saves).toHaveLength(3);
  expect(await status()).toEqual(end);
  await article.focus();
  await article.evaluate((book, index) => {
    const node = book.children[index].firstChild!;
    const range = document.createRange();
    range.selectNodeContents(node);
    const selection = window.getSelection()!;
    selection.removeAllRanges();
    selection.addRange(range);
  }, end.anchor.paragraph);
  const counter = page.locator(".reader-page-controls span[aria-live]");
  const before = await counter.innerText();
  await page.keyboard.press("ArrowRight");
  await expect(counter).toHaveText(before);
  await article.evaluate(() => window.getSelection()?.removeAllRanges());
  const [current, total] = before.split(" / ").map(Number);
  expect(total).toBeGreaterThan(current);
  for(let n=current; n<total; n++) await page.keyboard.press("PageDown");
  await expect(page.getByRole("button",{name:"Следующая страница"})).toBeDisabled();
  await expect.poll(async () => (await status()).anchor.paragraph).toBe(160);
  const last = await status();
  const savedCount = saves.length;
  await page.keyboard.press("ArrowRight");
  for (const [width,height] of [[740,360],[390,844],[844,390],[360,740]]) {
    await page.setViewportSize({width,height});
  }
  await expect.poll(()=>visible(last.anchor)).toBe(true);
  await page.waitForTimeout(600);
  await expect(article).toHaveAttribute("data-renderer","pages");
  expect(await status()).toEqual(last);
  expect(saves).toHaveLength(savedCount);
  console.log("paragraph/offset", original.anchor.paragraph, original.anchor.offset,
    "after turn", next.anchor.offset, "last", last.anchor.paragraph, last.anchor.offset, "saves", savedCount);
});

test("a failed page module leaves literal text and chapter links", async ({page})=>{
  await page.route("**/*PagedText*.js", route=>route.abort());
  await openWork(page);
  await page.getByRole("link",{name:/Читать на русском/}).click();
  await page.getByRole("button",{name:"Страницы",exact:true}).tap();
  await expect(page.getByRole("alert")).toContainText("Страницы недоступны");
  await expect(page.getByRole("article")).toContainText("Вступление");
  await page.getByRole("link",{name:"Next chapter"}).click();
  await expect(page.getByRole("article")).toHaveAttribute("data-renderer","plain");
  await expect(page.locator('[data-paragraph-index="80"]')).toContainText("山の夜");
});

test("discard a late page module after chapter navigation", async ({page})=>{
  let unblock!:()=>void;
  const blocked = new Promise<void>(resolve=>{unblock=resolve;});
  let started!:()=>void;
  const pending = new Promise<void>(resolve=>{started=resolve;});
  await page.route("**/*PagedText*.js",async route=>{
    started();
    await blocked;
    await route.abort();
  });
  await openWork(page);
  await page.getByRole("link",{name:/Читать на русском/}).click();
  await page.getByRole("button",{name:"Страницы",exact:true}).tap();
  await pending;
  await page.getByRole("link",{name:"Next chapter"}).click();
  await expect(page.locator('[data-paragraph-index="80"]')).toContainText("山の夜");
  unblock();
  await expect(page.getByRole("alert")).toContainText("Страницы недоступны");
  await expect(page.getByRole("heading",{name:"Chapter 2",exact:true})).toBeVisible();
  await expect(page.getByRole("article")).toHaveAttribute("data-renderer","plain");
  await expect(page.locator('[data-paragraph-index="80"]')).toContainText("山の夜");
});
