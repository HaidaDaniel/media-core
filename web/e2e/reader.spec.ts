// Build the production SPA into an overlay, leaving tracked webassets alone.
// Only the disposable server and its inbox see this synthetic book.
import { expect, test, type Page } from "@playwright/test";
import { execFileSync, spawn, type ChildProcess } from "node:child_process";
import { mkdirSync, mkdtempSync, readFileSync, readdirSync, renameSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";

const web = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const repo = path.dirname(web);
const address = "127.0.0.1:18161";
const origin = "http://" + address;
let workDir: string, library: string, secret: string, workID: string, edition: string;
let server: ChildProcess;

test.beforeAll(async ({ request }) => {
  test.setTimeout(180_000);
  workDir = mkdtempSync(path.join(tmpdir(), "media-reader-"));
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
  const chapterOne = [
    "第一章".repeat(120),
    "",
    "<ruby>漢字<rt>かんじ</rt></ruby> <script>literal</script> 😀",
    "",
    "Ж".repeat(180),
  ].join("\n");
  writeFileSync(path.join(book, "0001.txt"), chapterOne);
  for (let n = 3; n <= 52; n++) {
    writeFileSync(path.join(book, String(n).padStart(4, "0") + ".txt"), "原文 " + n);
  }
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
  const title = "夜の旅";
  const created = await post("works", {
    request_id: "reader-create", titles: [{ text: title, language: "ja", kind: "original", preferred: true, provenance: "manual" }],
    kind: "web_novel", language: "ja",
  }, csrf_token);
  workID = created.work_id;
  edition = created.edition_id;
  const source = { provider: "narou", source_id: "n1234a", language: "ja", title };
  await post("library-browser/sources", { ...source, edition_id: edition }, csrf_token);
  const preview = await post("library-browser/import-preview", {
    provider: source.provider, source_id: source.source_id, name: "book",
  }, csrf_token);
  expect(preview.edition_id).toBe(edition);
  const imported = await post("library-browser/import", { ...source, name: "book", edition_id: edition,
    base_revision: preview.base_revision, preview_id: preview.preview_id }, csrf_token);
  expect(imported.chapters).toBe(51);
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

test.use({ viewport: { width: 360, height: 740 }, hasTouch: true });

test("read a sparse original from Work and Content without changing progress", async ({ page }) => {
  await page.goto(origin + "/login");
  await login(page);
  await page.waitForURL(origin + "/");
  const progress = async () => (await (await page.request.get(origin + "/api/v1/editions/" + edition)).json()).data.progress;
  const before = await progress();
  const reads: string[] = [];
  page.on("request", req => { if (req.url().includes("/reader/")) reads.push(req.method() + " " + req.url()); });
  await page.goto(origin + "/works/" + workID);
  await page.getByRole("link", { name: /Читать на японском|Read original/ }).tap();
  const heading = (n: number) => page.getByRole("heading", { name: "Chapter " + n, exact: true });
  await expect(heading(1)).toBeFocused();
  const article = page.locator("article");
  const paragraphs = article.locator("p");
  await expect(paragraphs).toHaveCount(5);
  await expect(paragraphs.nth(1)).toHaveText("");
  await expect(paragraphs.nth(2)).toHaveText("<ruby>漢字<rt>かんじ</rt></ruby> <script>literal</script> 😀");
  await expect(paragraphs.nth(3)).toHaveText("");
  await expect(paragraphs.nth(4)).toHaveText("Ж".repeat(180));
  await expect(article.locator("ruby, rt, script, img")).toHaveCount(0);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  const first = page.url();
  await page.getByRole("link", { name: "Next chapter" }).tap();
  await expect(heading(3)).toBeFocused();
  const third = page.url();
  await page.reload();
  await expect(heading(3)).toBeFocused();
  await page.goBack();
  await expect(page).toHaveURL(first);
  await expect(heading(1)).toBeFocused();
  await page.keyboard.press("ArrowRight");
  await expect(heading(3)).toBeFocused();
  await page.getByText("Table of contents", { exact: true }).click();
  await page.getByRole("button", { name: "Next page" }).focus();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("link", { name: "Chapter 52" })).toBeVisible();
  await expect(page.getByRole("status")).toBeFocused();
  await page.keyboard.press("ArrowRight");
  await expect(heading(3)).toBeVisible();
  expect(page.url()).toBe(third);
  renameSync(library, library + ".offline");
  try {
    await page.getByRole("link", { name: "Next chapter" }).click();
    await expect(page.getByRole("alert")).toContainText("unavailable");
    await expect(page.getByRole("alert")).toBeFocused();
    await expect(page.getByRole("link", { name: "Return to chapter 3" })).toHaveAttribute("href", new URL(third).pathname);
    await expect(page.locator("article")).toHaveCount(0);
  } finally { renameSync(library + ".offline", library); }
  await page.getByRole("button", { name: "Retry" }).click();
  await expect(heading(4)).toBeFocused();
  await page.context().clearCookies();
  await page.keyboard.press("ArrowLeft");
  await expect(page.getByRole("alert")).toContainText("expired");
  await page.getByRole("link", { name: "Sign in again" }).click();
  await login(page);
  await expect(heading(3)).toBeFocused();
  expect(page.url()).toBe(third);
  await page.goto(origin + "/content");
  await page.getByLabel("Source id", { exact: true }).fill("n1234a");
  await page.getByRole("button", { name: "Find source" }).click();
  await page.getByRole("link", { name: /Читать на японском|Read original/ }).click();
  await expect(heading(1)).toBeFocused();
  await expect(page).toHaveURL(first);
  expect(reads.every(r => r.startsWith("GET ") && new URL(r.slice(4)).searchParams.get("chapter") !== "2")).toBe(true);
  expect(await progress()).toEqual(before);
});

test("device reading preferences persist, reflow at double zoom and reset", async ({ page }) => {
  await page.goto(origin + "/login");
  await login(page);
  await page.waitForURL(origin + "/");
  await page.goto(origin + "/works/" + workID);
  await page.getByRole("link", { name: /Читать на японском|Read original/ }).click();
  const settings = page.getByText("Reading settings", { exact: true });
  const checkSettingsFocus = async (width: number) => {
    await page.setViewportSize({ width, height: 740 });
    await page.reload();
    await expect(page.getByRole("heading", { name: "Chapter 1", exact: true })).toBeFocused();
    await page.keyboard.press("Shift+Tab");
    await expect(settings).toBeFocused();
    expect(await settings.evaluate(el => {
      const box = el.getBoundingClientRect();
      const header = document.querySelector(".shell-header")!.getBoundingClientRect();
      return box.top >= Math.max(0, header.bottom) && box.bottom <= innerHeight &&
        document.elementFromPoint(box.left + box.width / 2, box.top + box.height / 2) === el;
    })).toBe(true);
  };
  await checkSettingsFocus(360);
  await page.keyboard.press("Enter");
  const theme = page.getByLabel("Page theme");
  const article = page.getByRole("article");
  const reader = page.locator(".reader");
  const defaultSize = await article.evaluate(element => getComputedStyle(element).fontSize);
  const shellColor = await page.locator("body").evaluate(element => getComputedStyle(element).color);
  for (const color of ["dark", "light"]) {
    await theme.selectOption(color);
    await theme.focus();
    await page.keyboard.press("Tab");
    await expect(page.getByLabel("Font size")).toBeFocused();
    await expect(page.getByLabel("Font size")).toHaveCSS("outline-style", "solid");
  }
  await page.getByLabel("Font size").selectOption("1.75");
  await page.getByLabel("Line spacing").selectOption("2");
  await page.getByLabel("Text width").selectOption("32");
  await checkSettingsFocus(320);
  await checkSettingsFocus(360);
  await page.reload();
  await expect(page.getByRole("heading", { name: "Chapter 1", exact: true })).toBeFocused();
  await expect(reader).toHaveAttribute("data-theme", "light");
  await expect(article).toHaveCSS("font-size", "28px");
  await expect(article).toHaveCSS("line-height", "56px");
  await expect(reader).toHaveCSS("max-width", "512px");
  await expect(page.locator("body")).toHaveCSS("color", shellColor);
  // Exercise both visual viewport magnification and actual text reflow.
  const cdp = await page.context().newCDPSession(page);
  await cdp.send("Emulation.setPageScaleFactor", { pageScaleFactor: 2 });
  await expect.poll(() => page.evaluate(() => visualViewport?.scale)).toBe(2);
  await page.keyboard.press("ArrowRight");
  await expect(page.getByRole("heading", { name: "Chapter 3", exact: true })).toBeFocused();
  await page.keyboard.press("ArrowLeft");
  await expect(page.getByRole("heading", { name: "Chapter 1", exact: true })).toBeFocused();
  await cdp.send("Emulation.setPageScaleFactor", { pageScaleFactor: 1 });
  await cdp.detach();
  await page.setViewportSize({ width: 720, height: 900 });
  await reader.evaluate(element => { (element as HTMLElement).style.zoom = "2"; });
  await settings.click();
  expect(await reader.evaluate(el => el.scrollWidth <= el.clientWidth)).toBe(true);
  await page.getByRole("link", { name: "Next chapter" }).tap();
  await expect(page.getByRole("heading", { name: "Chapter 3", exact: true })).toBeFocused();
  await expect(article).toHaveCSS("font-size", "28px");
  await page.getByRole("button", { name: "Reset settings" }).click();
  await page.reload();
  await expect(reader).toHaveAttribute("data-theme", "dark");
  await expect(article).toHaveCSS("font-size", defaultSize);
});

// There is no browser publication command. Seed the two choices through the
// same Library API used by the publisher, against this test's database only.
function seedPublications() {
  const scratch = path.join(repo, "tmp/apk");
  mkdirSync(scratch, { recursive: true });
  const dir = mkdtempSync(path.join(scratch, "reader-seed-"));
  try {
    const fixture = path.join(dir, "main.go");
    writeFileSync(fixture, `package main
import (
 "context"
 "os"
 "strings"
 "github.com/HaidaDaniel/media-core/internal/store"
 "github.com/HaidaDaniel/media-core/internal/library"
)
func must[T any](v T, err error) T {
 if err != nil {panic(err)}
 return v
}
func main() {
 ctx := context.Background()
 db := must(store.Open(os.Args[1]))
 defer db.Close()
 st := must(library.New(db.DB(), os.Args[2]))
 src := must(st.Source(ctx, "narou", "n1234a"))
 order := must(st.ChapterOrder(ctx, src.SourceID, src.CurrentRevision, 0))
 var previous int64
 for _, text := range []string{"Первая версия", "Вторая версия", "Закрытый черновик"} {
  version := must(st.CreateTranslationVersion(ctx, library.CreateTranslationRequest{
   EditionID:src.EditionID, SourceRevision:src.CurrentRevision, Language:"ru", TranslatorRunID:text,
  }))
  if text == "Первая версия" { text += strings.Repeat("\\nК морю тихо спускался вечер. В окнах зажглись огни.", 130) }
  chapter := must(st.PutTranslationChapter(ctx,version.ID,1,[]byte(text),""))
  if previous > 0 && text == "Закрытый черновик" {
   must(st.PutTranslationChapter(ctx,version.ID,3,[]byte(text),""))
   break
  }
  choice := must(st.SelectChapter(ctx,library.ChapterChoice{
   EditionID:src.EditionID, SourceID:src.SourceID, Revision:src.CurrentRevision, Key:order.Entries[0].Key,
   Language:"ru", VersionID:version.ID, SourceSHA256:chapter.SourceSHA256, BlobSHA256:chapter.BlobSHA256, PreviousSeq:previous,
  }))
  previous = choice.Seq
 }
}`);
    execFileSync("go", ["run", fixture, path.join(workDir, "state"), library], { cwd: repo });
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
}

test("published choices stay pinned across reload and never expose a pending chapter", async ({ page, browser }) => {
  seedPublications();
  await page.goto(origin + "/login");
  await login(page);
  await page.waitForURL(origin + "/");
  await page.goto(origin + "/content");
  await page.getByLabel("Source id", {exact: true}).fill("n1234a");
  await page.getByRole("button", {name:"Find source"}).click();
  const lookup = page.getByRole("button", {name:"Find published translations"});
  await page.getByLabel("Translation chapter").fill("2");
  await expect(lookup).toBeDisabled();
  await page.getByLabel("Translation chapter").fill("1");
  await lookup.click();
  const choose = async (version: RegExp) => {
    await page.getByText(/Published translations \(/).click();
    await page.getByRole("link", {name:version}).click();
  };
  const article = page.getByRole("article");
  await choose(/ru #.*current/);
  await expect(article).toHaveText("Вторая версия");
  await expect(article).toHaveAccessibleName("Published translation");
  await expect(article).toHaveAttribute("lang", "ru");
  await choose(/ru #.*earlier/);
  await expect(article).toContainText("Первая версия");
  const older = page.url();
  await page.reload();
  await expect(article).toContainText("Первая версия");
  await expect(article).toHaveAccessibleName("Published translation");
  await expect(page.getByText(/Earlier publication/)).toBeVisible();
  await page.getByRole("link", {name:"Read original"}).click();
  await expect(article).toContainText("第一章");
  await expect(article).toHaveAccessibleName("Original text");
  await choose(/ru #.*current/);
  await expect(article).toHaveText("Вторая версия");
  await page.getByRole("link", {name:"Next chapter"}).click();
  await expect(page.getByText("Translation pending publication.")).toBeVisible();
  await expect(article).toHaveCount(0);
  await expect(page.getByText("Закрытый черновик")).toHaveCount(0);
  await expect(page.getByRole("heading", {name:"Chapter 3"})).toBeVisible();
  const bad = new URL(older);
  bad.searchParams.set("key", "unrelated");
  await page.goto(bad.href);
  await expect(page.getByRole("alert")).toBeVisible();
  await expect(article).toHaveCount(0);

  const status = async (p: Page) => (await (await p.request.get(origin +
    "/api/v1/library-browser/editions/" + edition + "/reading-anchor")).json()).data;
  await page.goto(older);
  await expect(article).toHaveAccessibleName("Published translation");
  const before = await status(page);
  const line = article.locator("p").nth(67);
  const y = await line.evaluate(el => el.getBoundingClientRect().top);
  await page.mouse.move(180,420);
  await page.mouse.wheel(0, Math.round(y-25));
  await expect(page.getByText("Позиция сохранена", {exact:true})).toBeVisible();
  const saved = await status(page);
  expect(saved.revision).toBe(before.revision+1);
  expect(saved.completed).toBe(before.completed);
  expect(saved.anchor).toMatchObject({language:"ru", selection:Number(bad.searchParams.get("selection")), paragraph:67});
  await page.close();

  // A cold server and a new session must retain the same pinned choice.
  await new Promise<void>(resolve => {
    server.once("exit", () => resolve());
    server.kill("SIGTERM");
  });
  server = spawn(path.join(workDir, "media-core"), ["serve", "--state-dir", path.join(workDir, "state"), "--listen", address], {
    cwd: workDir, env: { ...process.env, MEDIA_CORE_LIBRARY_ROOT: library }, stdio: "ignore",
  });
  const desktop = await browser.newPage({viewport:{width:1100,height:800}});
  try {
    await expect.poll(async () => {
      try { return (await desktop.request.get(origin + "/api/v1/library-browser/status")).status(); }
      catch { return 0; }
    }).toBe(401);
    await desktop.goto(origin + "/login");
    await login(desktop);
    await desktop.waitForURL(origin + "/");
    await desktop.goto(origin + "/works/" + workID);
    await desktop.getByRole("link",{name:/Продолжить · глава 1/}).click();
    await expect(desktop).toHaveURL(older);
    await expect(desktop.getByText(/Earlier publication/)).toBeVisible();
    await expect(desktop.getByRole("article").locator("p").nth(67)).toBeInViewport();
    expect(await status(desktop)).toEqual(saved);
    const marks = desktop.getByRole("button",{name:"Закладки",exact:true});
    await marks.click();
    await desktop.getByLabel("Название закладки").fill("Ранний перевод");
    await desktop.getByRole("button",{name:"Добавить закладку"}).click();
    await expect(desktop.getByText("Закладка сохранена")).toBeVisible();
    await desktop.getByRole("button",{name:"Закрыть",exact:true}).click();
    expect(await status(desktop)).toEqual(saved);
    await desktop.getByRole("button",{name:"Отметить главу прочитанной"}).click();
    await expect(desktop.getByText("Глава отмечена как прочитанная")).toBeVisible();
    const completed = await status(desktop);
    expect(completed.completed).toBe(1);
    expect(completed.anchor).toEqual(saved.anchor);
    await desktop.reload();
    await expect(desktop.getByRole("article")).toBeVisible();
    expect(await status(desktop)).toEqual(completed);

    // An earlier translation and a later original can both have a position.
    await desktop.getByRole("link",{name:"Read original"}).click();
    await desktop.getByRole("link",{name:"Next chapter"}).click();
    await expect(desktop.getByRole("heading", {name:"Chapter 3"})).toBeVisible();
    await desktop.getByRole("button",{name:"Отметить главу прочитанной"}).click();
    await expect(desktop.getByText("Глава отмечена как прочитанная")).toBeVisible();
    expect((await status(desktop)).anchor.chapter).toBe(3);
    await desktop.goto(older);
    await desktop.getByRole("button",{name:"Отметить главу прочитанной"}).click();
    await desktop.getByRole("button",{name:"Сверить позицию"}).click();
    await desktop.getByRole("button",{name:/Обновить прогресс и отметить/}).click();
    await expect(desktop.getByText("Глава отмечена как прочитанная")).toBeVisible();
    expect((await status(desktop)).anchor).toEqual(saved.anchor);
    const source = { provider: "narou", source_id: "n1234a", language:"ja", title:"夜の旅", edition_id:edition };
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
    writeFileSync(path.join(book,"0001.txt"),"改訂版".repeat(100));
    for (let n = 3; n <= 52; n++) {
      writeFileSync(path.join(book, String(n).padStart(4, "0") + ".txt"), "原文 " + n);
    }
    const preview = await importBook("import-preview",{provider:source.provider,source_id:source.source_id,name:"book"});
    await importBook("import",{...source,name:"book",base_revision:preview.base_revision,preview_id:preview.preview_id});
    await desktop.goto(origin + "/works/" + workID);
    await desktop.getByRole("link",{name:/Открыть новую редакцию/}).click();
    await expect(desktop.getByRole("article")).toContainText("改訂版");
    expect((await status(desktop)).relocation_required).toBe(true);
    const restart = desktop.getByRole("button",{name:"Начать главу заново"});
    await restart.click();
    await desktop.getByRole("button",{name:"Сверить позицию"}).click();
    await expect(desktop.getByRole("link",{name:/Выбранная версия · глава 3/})).toBeVisible();
    expect((await status(desktop)).relocation_required).toBe(true);
    await desktop.getByRole("button",{name:"Сохранить мою позицию"}).click();
    await expect(desktop.getByText("Позиция сохранена", {exact:true})).toBeVisible();
    expect((await status(desktop)).relocation_required).toBe(false);
    const afterRestart = await status(desktop);
    expect(afterRestart.completed).toBe(2);
    await marks.click();
    await desktop.getByRole("link",{name:/Ранний перевод.*Открыть прежнюю редакцию/}).click();
    await expect(desktop.getByText(/Архивная редакция/)).toBeVisible();
    await expect(desktop.getByRole("article")).toContainText("Первая версия");
    await expect(desktop.getByRole("article").locator("p").nth(67)).toBeInViewport();
    expect(await status(desktop)).toEqual(afterRestart);
  } finally { await desktop.close(); }
});
