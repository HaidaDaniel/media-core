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
    writeFileSync(path.join(book, String(n).padStart(4,"0")+".txt"),n===3?"字Слово😀".repeat(1800):"Глава "+n+" · 本 😀");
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
  await page.getByRole("link",{name:/Читать на японском/}).click();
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
  await page.getByRole("link",{name:/Читать на японском/}).click();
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
  await page.getByRole("link",{name:/Читать на японском/}).click();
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
    EditionID:src.EditionID,SourceID:src.SourceID,Revision:src.CurrentRevision,Key:order.Entries[3].Key,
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

// Keep the timing boundary from 0171. Measure receiver time and the
// separately observable navigation time, including the new renderer.
test("qualify bounded chapter navigation and layout cost",async ({page,browser})=>{
  test.setTimeout(180_000);
  const unexpected:string[]=[];
  let writes=0;
  page.on("request", r=>{
    if(new URL(r.url()).origin!==origin) unexpected.push(new URL(r.url()).origin);
    if(r.method()==="POST"&&r.url().endsWith("/reading-anchor")) writes++;
  });
  const heap = await page.context().newCDPSession(page);
  const used = async () => {
    await heap.send("HeapProfiler.collectGarbage");
    return Math.round((await heap.send("Runtime.getHeapUsage")).usedSize/1024);
  };
  let delay=0;
  const samples:{ms:number;bytes:number;chapter:number}[]=[];
  await page.route("**/reader/**",async route=>{
    const start=performance.now();
    const response=await route.fetch();
    const body=await response.body();
    const data=JSON.parse(body.toString()).data;
    expect(data.total).toBe(3000);
    expect(data.toc.length).toBeLessThanOrEqual(50);
    expect(body.length).toBeLessThan(128*1024);
    if(delay) await new Promise(resolve=>setTimeout(resolve,delay));
    samples.push({ms:performance.now()-start,bytes:body.length,chapter:data.chapter});
    await route.fulfill({response});
  });
  await openWork(page);
  await page.getByRole("link",{name:/Читать на японском/}).click();
  const article=page.getByRole("article");
  await expect(article).toContainText("Вступление");
  const p95=(a:number[])=>Math.round(a.sort((a,b)=>a-b)[18]);
  const runs=[];
  for(const mode of ["plain","pages"]){
    const start=performance.now();
    if(mode==="pages") await page.getByRole("button",{name:"Страницы",exact:true}).tap();
    await expect(article).toHaveAttribute("data-renderer",mode);
    const switchMs=Math.round(performance.now()-start);
    for(delay of [0,80]){
      samples.length=0;
      const nav:number[]=[];
      const heapKiB=[await used()];
      for(let i=0;i<20;i++){
        const chapter=i%2===0?2:1;
        const go=page.getByRole("link",{name:chapter===2?"Next chapter":"Previous chapter"});
        const began=performance.now();
        await go.press("Enter");
        await expect(page.getByRole("heading",{name:"Chapter "+chapter,exact:true})).toBeVisible();
        await expect(article).toHaveAttribute("data-renderer",mode);
        nav.push(performance.now()-began);
        expect(samples).toHaveLength(i+1);
        expect(samples[i].chapter).toBe(chapter);
        if((i+1)%10===0)heapKiB.push(await used());
      }
      runs.push({mode,delay,switchMs,calls:samples.length,bytes:samples.reduce((s,x)=>s+x.bytes,0),
        largest:Math.max(...samples.map(x=>x.bytes)),receiverP95:p95(samples.map(x=>x.ms)),navP95:p95(nav),heapKiB});
    }
  }
  expect(new Set(runs.map(r=>r.bytes)).size).toBe(1);
  expect(writes).toBe(0);
  expect(unexpected).toEqual([]);
  expect(runs.filter(run=>run.delay).every(run=>run.receiverP95>=75)).toBe(true);
  await heap.detach();
  console.log("qualification",JSON.stringify({browser:browser.version(),viewport:page.viewportSize(),writes,runs}));
});

type Point={paragraph:number;offset:number};
async function inView(page:Page, point:Point){
  return page.getByRole("article").evaluate((book,a)=>{
    const node=book.children[a.paragraph]?.firstChild;
    if(!(node instanceof Text))return false;
    const n=Array.from(node.data).slice(0,a.offset).join("").length;
    const range=document.createRange();
    range.setStart(node,n);
    range.setEnd(node,n+1);
    const rect=range.getBoundingClientRect(),box=book.getBoundingClientRect();
    return rect.left>=box.left-1 && rect.left<box.right && rect.top>=0 && rect.top<innerHeight;
  },point);
}

test("qualify a held save, rotation and bookmark after closing the first session",async ({browser})=>{
  const phone=await browser.newContext({viewport:{width:360,height:740},hasTouch:true});
  const endpoint=origin+"/api/v1/library-browser/editions/"+edition+"/reading-anchor";
  const status=async (p:Page)=>(await (await p.request.get(endpoint)).json()).data;
  let saved;
  try{
    const p=await phone.newPage();
    await openWork(p);
    await p.getByRole("link",{name:/Читать на японском/}).click();
    for(let i=0;i<2;i++)await p.getByRole("link",{name:"Next chapter"}).tap();
    const article=p.getByRole("article");
    await expect(article).toHaveText("字Слово😀".repeat(1800));
    const revision=(await status(p)).revision;
    await p.getByRole("button",{name:"Страницы",exact:true}).tap();
    await expect(article).toHaveAttribute("data-renderer","pages");
    let writes=0;
    let release!:()=>void;
    const hold=new Promise<void>(resolve=>{release=resolve;});
    await p.route("**/reading-anchor",async route=>{
      if(route.request().method()==="POST"){ writes++; await hold; }
      await route.continue();
    });
    try{
      await p.getByRole("button",{name:"Следующая страница"}).tap();
      await expect.poll(()=>writes).toBe(1);
      await p.setViewportSize({width:740,height:360});
    }finally{ release(); }
    await expect(p.getByText("Позиция сохранена",{exact:true})).toBeVisible();
    saved=await status(p);
    expect(saved.revision).toBe(revision+1);
    expect(saved.anchor.chapter).toBe(3);
    expect(saved.anchor.offset).toBeGreaterThan(0);
    await p.waitForTimeout(200);
    console.log("rotated viewport",await article.evaluate((book,a)=>{
      const node=book.children[a.paragraph].firstChild as Text;
      const n=Array.from(node.data).slice(0,a.offset).join("").length;
      const range=document.createRange();range.setStart(node,n);range.setEnd(node,n+1);
      const rect=range.getBoundingClientRect(),box=book.getBoundingClientRect();
      return JSON.stringify({offset:a.offset,y:rect.top,articleTop:box.top,height:innerHeight,renderer:book.dataset.renderer});
    },saved.anchor));
    await expect.poll(()=>inView(p,saved.anchor)).toBe(true);
    await p.getByRole("button",{name:"Закладки",exact:true}).click();
    await p.getByLabel("Название закладки").fill("Третий фрагмент");
    await p.getByRole("button",{name:"Добавить закладку"}).click();
    await expect(p.getByText("Закладка сохранена")).toBeVisible();
    expect(writes).toBe(1);
  }finally{await phone.close();}
  const desktop=await browser.newContext({viewport:{width:1080,height:800}});
  try{
    const p=await desktop.newPage();
    let writes=0;
    p.on("request",r=>{if(r.method()==="POST"&&r.url()===endpoint)writes++;});
    await openWork(p);
    await p.getByRole("link",{name:/Продолжить/}).click();
    const article=p.getByRole("article");
    await expect(article).toHaveAttribute("data-renderer","plain");
    await expect.poll(()=>inView(p,saved.anchor)).toBe(true);
    await p.getByRole("button",{name:"Страницы",exact:true}).click();
    await expect(article).toHaveAttribute("data-renderer","pages");
    await expect.poll(()=>inView(p,saved.anchor)).toBe(true);
    await p.getByRole("link",{name:"Previous chapter"}).click();
    await expect(p.getByRole("heading",{name:"Chapter 2",exact:true})).toBeVisible();
    await p.getByRole("button",{name:"Закладки",exact:true}).click();
    await p.getByRole("link",{name:/Третий фрагмент/}).click();
    await expect(p.getByRole("heading",{name:"Chapter 3",exact:true})).toBeVisible();
    await expect.poll(()=>inView(p,saved.anchor)).toBe(true);
    await p.waitForTimeout(600);
    expect(await status(p)).toEqual(saved);
    expect(writes).toBe(0);
    console.log("reopen + bookmark",saved.anchor.paragraph,saved.anchor.offset,"writes 1/0");
  }finally{await desktop.close();}
});

test("qualify published comparison and verify offline export order",async ({page,browser})=>{
  seedPublications();
  await openWork(page);
  await page.getByRole("link",{name:/Читать на японском/}).first().click();
  await page.getByRole("button",{name:"Страницы",exact:true}).tap();
  const article=page.getByRole("article");
  await expect(article).toHaveAttribute("data-renderer","pages");
  const choose=async (name:RegExp)=>{
    const link=page.getByRole("link",{name});
    if(!await link.isVisible())await page.getByText(/Published translations \(/).click();
    await link.click();
  };
  await choose(/ru #.*current/);
  await expect(article).toContainText("Вторая версия");
  await choose(/ru #1 .*earlier/);
  await expect(article).toContainText("Первая версия");
  await expect(article).toHaveAttribute("data-renderer","pages");
  await page.setViewportSize({width:1280,height:780});
  await page.getByRole("button",{name:"Сравнить версии"}).click();
  const dialog=page.getByRole("dialog",{name:"Сравнение версий"});
  await expect(dialog.getByRole("region",{name:"Открытая версия"})).toContainText("Первая версия");
  await expect(dialog.getByRole("region",{name:"Версия для сравнения"})).toContainText("Вторая версия");
  await expect(dialog).not.toContainText("черновик");
  await page.keyboard.press("Escape");
  await page.getByText("Скачать книгу",{exact:true}).click();
  const box=page.locator("details").filter({has:page.getByText("Скачать книгу",{exact:true})});
  await box.getByLabel("По позицию").fill("4");
  await box.getByRole("button",{name:"Проверить состав"}).click();
  await expect(box).toContainText("В файле глав — 2");
  await box.getByLabel("Подтверждаю право на выгрузку").check();
  const send=box.getByRole("button",{name:"Скачать EPUB"});
  await expect(send).toBeDisabled();
  await box.getByLabel("Скачать с пропусками").check();
  const pending=page.waitForEvent("download");
  await send.click();
  const file=await pending;
  const paths=JSON.parse(execFileSync("python3",["-c",[
    "import json,pathlib,sys,zipfile,xml.etree.ElementTree as ET",
    "z=zipfile.ZipFile(sys.argv[1])",
    "assert z.read('mimetype')==b'application/epub+zip'",
    "opf=ET.fromstring(z.read('EPUB/book.opf'))",
    "names={n.get('id'):n.get('href') for n in opf.findall('.//{*}item')}",
    "spine=[names[i.get('idref')] for i in opf.findall('.//{*}itemref')]",
    "toc=[a.get('href') for a in ET.fromstring(z.read('EPUB/nav.xhtml')).findall('.//{*}a')]",
    "assert spine==toc==['c1.xhtml','c2.xhtml']",
    "paths=[]",
    "for name in spine:",
    " p=pathlib.Path(sys.argv[2])/name",
    " p.write_bytes(z.read('EPUB/'+name))",
    " paths.append(p.as_uri())",
    "print(json.dumps(paths))",
  ].join("\n"),await file.path(),workDir],{encoding:"utf8"})) as string[];
  // Independent DOM rendering of the exported spine with all networking off.
  const offline=await browser.newContext({offline:true,javaScriptEnabled:false});
  try{
    const p=await offline.newPage();
    for(const [i,url] of paths.entries()){
      await p.goto(url);
      await expect(p.locator("body")).toContainText(i===0?"Первая версия":"Финал <4> & всё");
      await expect(p.locator("body")).not.toContainText(/Вторая версия|черновик/);
    }
    console.log("EPUB chapter order 1,4 with two omissions, offline spine readable");
  }finally{await offline.close();}
});
