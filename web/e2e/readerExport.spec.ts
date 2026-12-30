// Build the production SPA into an overlay, leaving tracked webassets alone.
// Only the disposable server and its inbox see this synthetic book.
import { expect, test, type Page } from "@playwright/test";
import { execFileSync, spawn, type ChildProcess } from "node:child_process";
import { mkdirSync, mkdtempSync, readFileSync, readdirSync, renameSync, rmSync, writeFileSync } from "node:fs";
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
  workDir = mkdtempSync(path.join(tmpdir(), "media-export-"));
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
  for (let n = 3; n <= 4; n++) {
    writeFileSync(path.join(book, String(n).padStart(4, "0") + ".txt"), "原文 " + n);
  }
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
  const title = "夜の旅 & <本>";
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
  expect(imported.chapters).toBe(3);
  seedPublications();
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
  if text == "Вторая версия" { text += strings.Repeat("\\nПоздняя редакция.", 90) }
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
  if previous==1 {
   last:=must(st.PutTranslationChapter(ctx,version.ID,4,[]byte("Финал <4> & всё"),""))
   must(st.SelectChapter(ctx,library.ChapterChoice{
    EditionID:src.EditionID,SourceID:src.SourceID,Revision:src.CurrentRevision,Key:order.Entries[2].Key,
    Language:"ru",VersionID:version.ID,SourceSHA256:last.SourceSHA256,BlobSHA256:last.BlobSHA256,
   }))
  }
 }
}`);
    execFileSync("go", ["run", fixture, path.join(workDir, "state"), library], { cwd: repo });
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
}

test("download only the reviewed version with explicit gaps", async ({ page, browser }) => {
  console.log("Chromium", browser.version(), page.viewportSize());
  await page.goto(origin + "/login");
  await login(page);
  await page.waitForURL(origin + "/");
  const progress = async () => (await (await page.request.get(origin + "/api/v1/editions/" + edition)).json()).data.progress;
  const before = await progress();
  await page.goto(origin + "/works/" + workID);
  await page.getByRole("link", { name: /Читать на японском|Read original/ }).tap();
  await page.getByText(/Published translations \(/).click();
  await page.getByRole("link", {name:/ru #1 .*earlier/}).click();
  await expect(page.locator("article")).toContainText("Первая версия");
  await page.getByText("Скачать книгу", {exact:true}).click({timeout:3000});
  const box = page.locator("details").filter({has: page.getByText("Скачать книгу", { exact:true })});
  await expect(box.getByLabel("Версия для файла").locator("option:checked")).toContainText("ru #1");
  const preview = box.getByRole("button", { name:"Проверить состав" });
  const rights = box.getByLabel("Подтверждаю право на выгрузку");
  const accept = box.getByLabel("Скачать с пропусками");
  const epub = box.getByRole("button", { name:"Скачать EPUB" });
  await preview.click();
  await expect(box).toContainText("Нет в этой версии");
  await expect(box).toContainText("В файле глав — 2");
  await rights.check();
  await expect(epub).toBeDisabled();
  await accept.check();
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  let downloads = 0;
  page.on("download", () => downloads++);
  const first = page.waitForEvent("download");
  await epub.click();
  const book = await first;
  expect(book.suggestedFilename()).toBe("book.epub");
  execFileSync("python3", ["-c", [
    "import sys,zipfile,xml.etree.ElementTree as ET",
    "z=zipfile.ZipFile(sys.argv[1])",
    "assert z.read('mimetype')==b'application/epub+zip'",
    "assert ET.fromstring(z.read('EPUB/book.opf')).find('.//{*}title').text=='夜の旅 & <本>'",
    "toc=ET.fromstring(z.read('EPUB/nav.xhtml')).findall('.//{*}a')",
    "assert [a.get('href') for a in toc]==['c1.xhtml','c2.xhtml']",
    "texts=[''.join(ET.fromstring(z.read('EPUB/'+a.get('href'))).itertext()) for a in toc]",
    "assert 'Первая версия' in texts[0] and 'Финал <4> & всё' in texts[1]",
    "assert all('Вторая версия' not in s and 'черновик' not in s for s in texts)",
  ].join("\n"), await book.path()]);
  await expect(box).toContainText("Файл передан браузеру");
  await box.getByLabel("Формат файла").selectOption("txt");
  await preview.click();
  await box.getByRole("checkbox").first().uncheck();
  await expect(rights).toHaveCount(0);
  await preview.click();
  await expect(box).toContainText("В файле глав — 1");
  await rights.check();
  await accept.check();
  const txt = box.getByRole("button", { name:"Скачать TXT" });
  const second = page.waitForEvent("download");
  await txt.click();
  const file = await second;
  expect(file.suggestedFilename()).toBe("book.txt");
  const text = readFileSync(await file.path(), "utf8");
  expect(text).toContain("夜の旅 & <本>");
  expect(text).toContain("Финал <4> & всё");
  expect(text).not.toMatch(/Первая версия|Вторая версия|черновик|原文/);
  expect(await progress()).toEqual(before);
  await preview.click();
  await rights.check();
  await accept.check();
  await page.context().clearCookies();
  await txt.click();
  await expect(box.getByRole("alert")).toContainText(/Сеанс завершён|Разрешение истекло/);
  await expect(box).not.toContainText("Файл передан браузеру");
  expect(downloads).toBe(2);
});

test("compare two published texts without moving the saved position", async ({page}) => {
  await page.goto(origin + "/login");
  await login(page);
  await page.waitForURL(origin + "/");
  await page.goto(origin + "/works/" + workID);
  await page.getByRole("link", {name:/Читать на японском|Read original/}).click();
  await page.getByText(/Published translations \(/).click();
  await page.getByRole("link", {name:/ru #1 .*earlier/}).click();
  await expect(page.locator("article")).toContainText("Первая версия");
  const position = async () => (await (await page.request.get(origin+"/api/v1/library-browser/editions/"+edition+"/reading-anchor")).json()).data;
  const before = await position();
  let saves = 0;
  page.on("request", req => {if (req.url().includes("reading-anchor") && req.method()==="POST") saves++});
  const compare = page.getByRole("button",{name:"Сравнить версии"});
  await compare.click({timeout:3000});
  const dialog = page.getByRole("dialog",{name:"Сравнение версий"});
  const left = dialog.getByRole("region",{name:"Открытая версия",includeHidden:true});
  const right = dialog.getByRole("region",{name:"Версия для сравнения",includeHidden:true});
  await expect(left).toContainText("Первая версия");
  await left.evaluate(el=>el.scrollTop=350);
  await dialog.getByRole("button",{name:"Второй текст"}).click();
  await expect(right).toContainText("Вторая версия");
  await right.evaluate(el=>el.scrollTop=150);
  await dialog.getByRole("button",{name:"Первый текст"}).click();
  expect(await left.evaluate(el=>el.scrollTop)).toBe(350);
  await page.setViewportSize({width:1280,height:780});
  await expect(left).toBeVisible();
  await expect(right).toBeVisible();
  expect(await right.evaluate(el=>el.scrollTop)).toBe(150);
  expect((await right.boundingBox())!.x).toBeGreaterThan((await left.boundingBox())!.x);
  await page.keyboard.press("Escape");
  await expect(dialog).toBeHidden();
  await expect(compare).toBeFocused();
  await page.route("**/reader/**",async route=>{
    const response=await route.fetch();
    const json=await response.json();
    json.data.chapter_key="wrong";
    await route.fulfill({response,json});
  });
  await compare.click();
  await expect(dialog.getByRole("alert")).toContainText("недоступен");
  await expect(right).not.toContainText("Вторая версия");
  await expect(left).toContainText("Первая версия");
  await page.unroute("**/reader/**");
  await dialog.getByRole("button",{name:"Повторить"}).click();
  await expect(right).toContainText("Вторая версия");
  await dialog.getByRole("button",{name:"Выйти из сравнения"}).click();
  await page.waitForTimeout(550);
  expect(saves).toBe(0);
  await page.reload();
  await expect(page.locator("article")).toContainText("Первая версия");
  expect(await position()).toEqual(before);
});
