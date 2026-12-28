import { expect, test, type Page } from "@playwright/test";
import { writeFileSync } from "node:fs";
import path from "node:path";
import { WatchProcesses, artifacts, proof, sha, title, withNarou } from "./watchProcesses";

const sequence = (count: number) => Array.from({ length: count }, (_, i) => i + 1);

function original(number: number) {
  const paragraphs = [1, 2, 3].map(i =>
    "Квалификационная глава " + number + ", абзац " + i + ". Текст детерминирован и пригоден только для офлайн-квалификации.");
  // The maintained CLI includes both the work title and the fixture h1.
  if (withNarou) return title + " 第" + number + "話 第" + number + "話 " + title + "\n\n" + paragraphs.join("\n") + "\n";
  return title + " — глава " + number + "\n\n" + paragraphs.join("\n\n") + "\n";
}

async function readLast(page: Page, n: number) {
  await page.getByRole("link", { name: /Read original/ }).click();
  await expect(page.locator("article")).toContainText("Квалификационная глава 1, абзац 1.");
  await page.getByText("Table of contents", { exact: true }).click();
  await page.getByRole("link", { name: new RegExp("^Chapter " + n + "\\b") }).click();
  await expect(page.locator("article")).toContainText("Квалификационная глава " + n + ", абзац 3.");
  await page.screenshot({ path: path.join(proof, "reader-" + n + ".png"), fullPage: true });
}

test("loopback MCP with fixture books · baseline, interruption, replay and capability loss", async ({ page }) => {
  const f = new WatchProcesses();
  const button = (name: string) => page.getByRole("button", { name, exact: true });
  try {
    await f.start();
    const api = f.origin + "/api/v1/library-browser";
    const writes: { path: string; data: unknown }[] = [];
    page.on("request", request => {
      if (request.method() === "POST" && request.url().startsWith(api + "/")) {
        writes.push({ path: request.url().slice(api.length), data: request.postDataJSON() });
      }
    });
    const get = async (suffix: string) => {
      const response = await page.request.get(api + suffix);
      expect(response.status(), suffix).toBe(200);
      const result = await response.json();
      expect(result.ok).toBe(true);
      return result.data;
    };
    const source = () => get("/sources/narou/n1234a");
    const openContent = async () => {
      await page.goto(f.origin + "/content");
      await page.getByText("Advanced tools and connections", { exact: true }).click();
      await page.getByLabel("Source id", { exact: true }).fill("n1234a");
      await button("Find source").click();
      await page.getByText("Source and revision details", { exact: true }).click();
    };
    const login = async () => {
      await page.goto(f.origin + "/login");
      await page.getByLabel("Owner secret").fill(f.owner);
      await page.getByRole("button", { name: /sign in/i }).click();
      await page.waitForURL(f.origin + "/");
    };
    await login();
    await page.goto(f.origin + "/add");
    await page.getByText("Add a Narou book", { exact: true }).click();
    const url = "https://ncode.syosetu.com/n1234a/";
    await page.getByLabel("Narou book URL").fill(url);
    await page.getByLabel("Book title").fill(title);
    await button("Preview source").click();
    await expect(page.getByText(url, { exact: true })).toBeVisible();
    await button("Save and monitor").click();
    await expect(page.getByText(/Source saved/)).toBeVisible();
    expect(writes.filter(w => w.path === "/watch/confirm")).toEqual([{
      path: "/watch/confirm", data: expect.objectContaining({ monitor: true, url, title, request_id: expect.any(String) }),
    }]);
    await page.getByRole("link", { name: "Open work" }).click();
    await page.waitForURL(/\/works\//);
    const work = page.url();
    const edition = (await source()).source.edition_id;
    const base = "/editions/" + edition;
    const download = base + "/downloads/n1234a";
    const plan = () => get(download);
    const checkBook = async (count: number) => {
      const view = await source();
      const revision = view.source.current_revision;
      expect(revision).toMatch(/^[0-9a-f]{64}$/);
      const expected = sequence(count).map(number => ({ number, source_sha256: sha(original(number)) }));
      expect(view.current_inventory.chapters).toMatchObject(expected);
      for (const { number, source_sha256 } of expected) {
        const chapter = await get(base + "/reader/narou/n1234a/" + revision + "?chapter=" + number);
        expect(chapter).toMatchObject({ edition_id: edition, revision, total: count,
          chapter: number, text: original(number), source_sha256 });
        expect(sha(chapter.text)).toBe(source_sha256);
      }
      expect(await plan()).toMatchObject({ state: "ready", available: count, local: count, missing: 0, revision });
      return { revision, chapters: expected };
    };

    await openContent();
    await expect(page.getByText(/Waiting for the first complete catalog/)).toBeVisible();
    f.tick();
    await button("Refresh status").click();
    await expect(button("Download missing")).toBeEnabled();
    const baseline = await plan();
    expect(baseline).toMatchObject({ available: 5, missing: 5, local: 0, jobs: [] });
    expect(f.inspect()).toMatchObject({ metadata: 0, jobs: 0 });
    await button("Download missing").click();
    await expect(page.getByRole("dialog")).toContainText("Chapters · 1, 2, 3, 4, 5");
    await button("Confirm download").click();
    await expect(page.getByText(/Queued 5 chapter/)).toBeVisible();
    expect(writes.filter(w => w.path === download)).toEqual([{ path: download,
      data: { action: "missing", confirm: true, plan_id: baseline.plan_id, intent_id: expect.any(String) } }]);
    f.tick();
    const five = await checkBook(5);
    await button("Refresh status").click();
    await expect(page.getByText("Revision: " + five.revision, { exact: false })).toBeVisible();
    await button("Enable automatic downloads").click();
    await expect(button("Switch to manual")).toBeEnabled();
    await readLast(page, 5);
    await openContent();
    await expect(button("Switch to manual")).toBeEnabled();
    f.advance();
    f.inspect("interrupt");
    f.tick(true);
    const interrupted = f.inspect();
    expect(interrupted).toEqual({ metadata: 1, pending: 1, inbox: 1, ready: 0, receipts: 0, jobs: 1, runs: 1, revisions: 1 });
    expect(f.episodes()).toEqual(sequence(5));
    expect(await plan()).toMatchObject({ state: "sync_pending", local: 5 });
    await button("Refresh status").click();
    await expect(page.getByText(/Catalog update in progress/)).toBeVisible();
    await expect(button("Download missing")).toHaveCount(0);
    await expect(page.getByRole("link", { name: /Read original/ })).toBeVisible();
    await expect(page.getByText(title, { exact: false }).first()).toBeVisible();
    await page.screenshot({ path: path.join(proof, "interrupted.png"), fullPage: true });

    f.inspect("recover");
    await f.restartWatcher(true);
    await f.restartCore();
    // Session state is in-memory. Resume from the persisted library
    // through a fresh login after the server process is replaced.
    expect((await page.request.get(api + download)).status()).toBe(401);
    await login();
    f.tick();
    const eight = await checkBook(8);
    expect(eight.revision).not.toBe(five.revision);
    const recovered = f.inspect();
    expect(recovered).toEqual({ metadata: 1, pending: 0, inbox: 0, ready: 1, receipts: 1, jobs: 2, runs: 2, revisions: 2 });
    await openContent();
    await expect(page.getByText("Revision: " + eight.revision, { exact: false })).toBeVisible();
    await expect(page.getByText(/Catalog update in progress/)).toHaveCount(0);
    await readLast(page, 8);
    const cursor = f.cursor();
    expect(cursor).toEqual(expect.stringMatching(/.+/));
    f.tick();
    f.inspect("lose-cursor");
    expect(f.cursor()).toBe("evt_lost");
    f.tick();
    expect(f.cursor()).toBe(cursor);
    expect(f.inspect()).toEqual(recovered);
    expect((await plan()).jobs).toMatchObject([
      { count: 3, attempts: 1, published_revision: eight.revision },
      { count: 5, attempts: 1, published_revision: five.revision },
    ]);
    expect(await checkBook(8)).toEqual(eight);
    expect(f.episodes()).toEqual(sequence(8));

    const showWatch = async () => {
      await page.goto(work);
      await page.getByText("Sources and monitoring", { exact: true }).click();
    };
    await f.restartWatcher(false);
    await showWatch();
    await expect(page.getByText("Manual checks are unavailable on this watcher.")).toBeVisible();
    await expect(button("Check now")).toBeDisabled();
    await expect(page.getByText(title, { exact: false }).first()).toBeVisible();
    await page.screenshot({ path: path.join(proof, "read-only.png"), fullPage: true });
    await f.restartWatcher(true);
    await showWatch();
    await expect(button("Check now")).toBeEnabled();
    writeFileSync(path.join(proof, "summary.json"), JSON.stringify({ ...artifacts(), title,
      five, interrupted, eight, recovered, replay: f.inspect(), episodes: f.episodes(),
      capability: "write enabled → read only → enabled", realSource: false, realDownloader: withNarou, storageGuard: withNarou,
      translator: false, nas: false }, null, 2) + "\n");
  } finally { await f.stop(); }
});
