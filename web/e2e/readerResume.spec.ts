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
let origin: string;
let workDir: string, library: string, secret: string, workID: string, edition: string;
let server: ChildProcess;

test.beforeAll(async ({ request }) => {
  test.setTimeout(180_000);
  workDir = mkdtempSync(path.join(tmpdir(), "media-resume-"));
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
    "Абзац " + n + ". " + "Тихий вечер в горах. ".repeat(n === 80 ? 150 : 6)).join("\n"));
  const socket = createServer();
  await new Promise<void>((resolve, reject) => {
    socket.once("error", reject);
    socket.listen(0, "127.0.0.1", resolve);
  });
  const addr = socket.address();
  if (!addr || typeof addr === "string") throw new Error("No local reader address");
  const address = "127.0.0.1:" + addr.port;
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
  expect(imported.chapters).toBe(2);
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

test("chapter two resumes across sessions and an older tab cannot overwrite it", async ({ page, browser }) => {
  await openWork(page);
  const endpoint = origin + "/api/v1/library-browser/editions/" + edition + "/reading-anchor";
  const status = async (p: Page) => (await (await p.request.get(endpoint)).json()).data;
  await page.getByRole("link", { name: /Читать на русском/ }).click();
  await page.getByRole("link", { name: "Next chapter" }).click();
  const paragraph = (p: Page, index: number) => p.locator('[data-paragraph-index="' + index + '"]');
  await expect(paragraph(page, 80)).toHaveCount(1);
  expect((await status(page)).revision).toBe(0);
  await move(page, 80);
  await expect.poll(async () => (await status(page)).anchor?.chapter).toBe(2);
  const saved = await status(page);
  expect(saved.anchor.paragraph).toBe(80);
  expect(saved.anchor.offset).toBeGreaterThan(500);
  const assertSentence = async (p: Page) => {
    const y = await paragraph(p, 80).evaluate((element, offset) => {
      const node = element.firstChild as Text;
      const start = Array.from(node.data).slice(0, offset).join("").length;
      const range = document.createRange();
      range.setStart(node, start);
      range.setEnd(node, start + 1);
      return range.getBoundingClientRect().top;
    }, saved.anchor.offset);
    expect(y).toBeGreaterThanOrEqual(32);
    expect(y).toBeLessThan(160);
  };
  await expect(page.getByText("Позиция сохранена", {exact:true})).toBeVisible();
  const marks = (p:Page) => p.getByRole("button",{name:"Закладки",exact:true});
  const markURL = endpoint.replace("reading-anchor","bookmarks");
  const bookmarkIDs: string[] = [];
  await page.route("**/bookmarks",async route => {
    if (route.request().method() !== "POST") return route.continue();
    const body = route.request().postDataJSON();
    expect(body.anchor).toEqual(saved.anchor);
    bookmarkIDs.push(body.request_id);
    if (bookmarkIDs.length === 1) { await route.fetch(); return route.abort(); }
    return route.continue();
  });
  await marks(page).click();
  await expect(page.getByText("Закладок пока нет")).toBeVisible();
  await page.getByLabel("Название закладки").fill("У окна");
  await page.getByRole("button",{name:"Добавить закладку"}).click();
  await page.getByRole("button",{name:"Повторить запрос"}).click();
  await expect(page.getByText("Закладка сохранена")).toBeVisible();
  const y = await page.evaluate(() => window.scrollY);
  await page.getByRole("dialog").hover();
  await page.mouse.wheel(0,900);
  await page.mouse.wheel(0,900);
  await page.evaluate(() => new Promise<void>(resolve => requestAnimationFrame(() => requestAnimationFrame(() => resolve()))));
  expect(await page.evaluate(() => window.scrollY)).toBe(y);
  expect(bookmarkIDs).toEqual([bookmarkIDs[0],bookmarkIDs[0]]);
  expect((await (await page.request.get(markURL)).json()).data.items).toHaveLength(1);
  expect(await status(page)).toEqual(saved);
  await page.getByRole("button",{name:"Закрыть",exact:true}).click();
  await page.reload();
  await expect(paragraph(page, 80)).toBeInViewport();
  await assertSentence(page);
  expect((await status(page)).revision).toBe(saved.revision);
  await page.close();
  const context = await browser.newContext({ viewport: {width:1100,height:800} });
  const desktop = await context.newPage();
  try {
    await openWork(desktop);
    const resume = desktop.getByRole("link", {name:/Продолжить/});
    await expect(resume).toBeVisible();
    await desktop.evaluate(() => localStorage.setItem("media-core.reader.appearance.v1", JSON.stringify({size:1.75})));
    await resume.click();
    await expect(paragraph(desktop,80)).toBeInViewport();
    await assertSentence(desktop);
    await expect(desktop.getByRole("article")).toHaveCSS("font-size","28px");
    expect((await status(desktop)).revision).toBe(saved.revision);
    const stale = await desktop.context().newPage();
    await stale.goto(desktop.url());
    await expect(paragraph(stale,80)).toBeInViewport();
    let finish!: () => void;
    const delayed = new Promise<void>(resolve => { finish = resolve; });
    const completion = desktop.getByRole("button",{name:"Отметить главу прочитанной"});
    await desktop.route("**/reading-anchor", async route => {
      await delayed;
      await route.continue();
    }, {times:1});
    const firstSave = desktop.waitForRequest(r => r.method() === "POST" && r.url().endsWith("/reading-anchor"));
    await move(desktop,103);
    await firstSave;
    try {
      await move(desktop,110);
      await expect(completion).toBeDisabled();
      await expect(desktop.getByText("Сохраняем позицию…")).toBeVisible();
    } finally { finish(); }
    await expect(desktop.getByText("Позиция сохранена", {exact:true})).toBeVisible();
    await expect(completion).toBeEnabled();
    let latest = await status(desktop);
    expect(latest.anchor.paragraph).toBe(110);
    expect(latest.completed).toBe(0);
    await move(stale, 99);
    await expect(stale.getByText(/Позиция изменилась/)).toBeVisible();
    expect(await status(desktop)).toEqual(latest);
    await stale.getByRole("button", {name:"Сверить позицию"}).click();
    await expect(stale.getByRole("link", {name:/Продолжить с сервера/})).toBeVisible();
    expect(await status(desktop)).toEqual(latest);
    await move(desktop,115);
    await expect(desktop.getByText("Позиция сохранена", {exact:true})).toBeVisible();
    latest = await status(desktop);
    await stale.getByRole("button", {name:"Сохранить мою позицию"}).click();
    await expect(stale.getByRole("button", {name:"Сверить позицию"})).toBeVisible();
    expect(await status(desktop)).toEqual(latest);
    // A blocked progress writer cannot serve as a bookmark coordinate.
    await move(stale,60);
    await expect(paragraph(stale,99)).not.toBeInViewport();
    await marks(stale).click();
    await stale.getByLabel("Название закладки").fill("Другой абзац");
    await stale.getByRole("button",{name:"Добавить закладку"}).click();
    await expect(stale.getByText("Закладка сохранена")).toBeVisible();
    const secondMark = (await (await stale.request.get(markURL)).json()).data.items[0];
    expect(secondMark.anchor.paragraph).toBe(60);
    expect(await status(desktop)).toEqual(latest);
    await stale.close();
    const lost: string[] = [];
    await desktop.route("**/reading-anchor", async route => {
      if (route.request().method() !== "POST") return route.continue();
      lost.push(route.request().postDataJSON().request_id);
      if (lost.length === 1) { await route.fetch(); return route.abort(); }
      return route.continue();
    });
    await move(desktop,122);
    await expect(desktop.getByText(/Сохранение не подтверждено/)).toBeVisible();
    await desktop.getByRole("button",{name:"Повторить сохранение"}).click();
    await expect(desktop.getByText("Позиция сохранена", {exact:true})).toBeVisible();
    expect(lost).toEqual([lost[0],lost[0]]);
    expect((await status(desktop)).revision).toBe(latest.revision+1);
    expect((await status(desktop)).completed).toBe(0);
    await move(desktop, 110);
    await desktop.getByRole("button",{name:"Сверить позицию"}).click();
    await desktop.getByRole("button",{name:"Сохранить мою позицию"}).click();
    await expect(desktop.getByText("Позиция сохранена", {exact:true})).toBeVisible();
    expect((await status(desktop)).anchor.paragraph).toBe(110);
    await desktop.goto(origin+"/works/"+workID);
    await desktop.getByRole("link",{name:"С начала",exact:true}).click();
    await expect(desktop.getByRole("heading",{name:"Chapter 1",exact:true})).toBeVisible();
    expect((await status(desktop)).revision).toBe(latest.revision+2);
    const source = { provider: "narou", source_id: "n1234a", language:"ru", title:"Окно", edition_id:edition };
    const session = await desktop.request.get(origin + "/api/v1/session");
    const headers = {Origin:origin,"X-CSRF-Token":(await session.json()).data.csrf_token};
    const importBook = async (step: string,data: unknown) => {
      const response = await desktop.request.post(origin+"/api/v1/library-browser/"+step, {headers,data});
      const result = await response.json();
      expect(result.ok, result.error?.code).toBe(true);
      return result.data;
    };
    const book = path.join(library, "inbox", "book");
    mkdirSync(book, {recursive:true});
    writeFileSync(path.join(book,"0001.txt"),"Вступление");
    writeFileSync(path.join(book,"0002.txt"),"Новая редакция");
    const preview = await importBook("import-preview",{provider:source.provider,source_id:source.source_id,name:"book"});
    await importBook("import",{...source,name:"book",base_revision:preview.base_revision,preview_id:preview.preview_id});
    await desktop.goto(origin + "/works/" + workID);
    await desktop.getByRole("link",{name:/Открыть новую редакцию/}).click();
    await expect(desktop.getByRole("article")).toContainText("Новая редакция");
    expect((await status(desktop)).relocation_required).toBe(true);
    await desktop.getByRole("button",{name:"Начать главу заново"}).click();
    await expect(desktop.getByText("Позиция сохранена", {exact:true})).toBeVisible();
    const relocated = await status(desktop);
    expect(relocated.anchor.paragraph).toBe(0);
    expect(relocated.anchor.offset).toBe(0);
    expect(relocated.relocation_required).toBe(false);
    expect(relocated.completed).toBe(0);
    await desktop.getByRole("button",{name:"Отметить главу прочитанной"}).click();
    await expect(desktop.getByText("Глава отмечена как прочитанная")).toBeVisible();
    const finalState = await status(desktop);
    expect(finalState.completed).toBe(1);
    await marks(desktop).click();
    await desktop.getByRole("link",{name:/У окна.*Открыть прежнюю редакцию/}).click();
    await expect(desktop.getByText(/Архивная редакция/)).toBeVisible();
    await assertSentence(desktop);
    await desktop.reload();
    await expect(desktop.getByText(/Архивная редакция/)).toBeVisible();
    await assertSentence(desktop);
    await marks(desktop).click();
    await desktop.getByRole("button",{name:"Удалить закладку У окна"}).click();
    await desktop.getByRole("button",{name:"Подтвердить удаление"}).click();
    await expect(desktop.getByText("Закладка удалена")).toBeVisible();
    await desktop.reload();
    await expect(desktop.getByText(/Закладка удалена или/)).toBeVisible();
    expect(await status(desktop)).toEqual(finalState);
  } finally { await context.close(); }
});
