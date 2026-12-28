import { expect, test } from "@playwright/test";
import { WatchFixture } from "./watchFixture";

const fixture = new WatchFixture();
test.beforeAll(async ({ request }) => {
  test.setTimeout(180_000);
  fixture.sparse = true;
  await fixture.start(request);
});
test.afterAll(async () => { await fixture.stop(); });
test.use({ viewport: { width: 360, height: 740 }, hasTouch: true });

test("first sparse download, persisted pause and new local revision on a temporary library", async ({ page }, info) => {
  await fixture.login(page);
  const button = (name: string) => page.getByRole("button", { name, exact: true });
  await page.goto(fixture.origin + "/add");
  await page.getByText("Add a Narou book", { exact: true }).tap();
  await page.getByLabel("Narou book URL").fill("https://ncode.syosetu.com/n1234a/");
  await page.getByLabel("Book title").fill("Fixture · Sparse catalog");
  await button("Preview source").tap();
  await button("Save and monitor").tap();
  await expect(page.getByText(/Source saved/)).toBeVisible();

  const api = fixture.origin + "/api/v1";
  const source = (await (await page.request.get(api + "/library-browser/sources/narou/n1234a")).json()).data.source;
  const path = api + "/library-browser/editions/" + source.edition_id + "/downloads/n1234a";
  const plan = async () => (await (await page.request.get(path)).json()).data;
  const lookup = async () => {
    await page.getByText("Advanced tools and connections", { exact: true }).click();
    await page.getByLabel("Source id", { exact: true }).fill("n1234a");
    await button("Find source").tap();
  };
  await page.goto(fixture.origin + "/content");
  await lookup();
  await expect(page.getByText(/Waiting for the first complete catalog/)).toBeVisible();
  await expect(button("Download missing")).toHaveCount(0);
  await fixture.seedInventory();
  await button("Refresh status").tap();
  await expect(button("Download missing")).toBeEnabled();
  const panel = page.getByRole("region", { name: "Original downloads" });
  const first = await plan();
  expect(first).toMatchObject({ available: 3, removed: 1, local: 0, missing: 3, jobs: [] });
  await panel.getByText(/Choose chapters/).tap();
  await expect(page.getByLabel("Chapter 9 · Unavailable")).toBeDisabled();
  await expect(page.getByLabel("Chapter 2 · Missing")).toHaveCount(0);
  await button("Download missing").tap();
  await expect(page.getByRole("dialog")).toContainText("Chapters · 1, 3, 42");
  const submissions: unknown[] = [];
  page.on("request", request => {
    if (request.method() === "POST" && request.url() === path) submissions.push(request.postDataJSON());
  });
  await button("Confirm download").evaluate((b: HTMLButtonElement) => { b.click(); b.click(); });
  await expect(panel.getByText(/Queued 3 chapter/)).toBeVisible();
  await expect(button("Download missing")).toBeDisabled();
  await expect(panel.getByText("queued", { exact: true })).toBeVisible();
  expect(submissions).toEqual([{ action: "missing", confirm: true, plan_id: first.plan_id, intent_id: expect.any(String) }]);
  const queued = await plan();
  expect(queued.jobs).toHaveLength(1);
  expect(queued.jobs[0]).toMatchObject({ status: "queued", count: 3, attempts: 0 });
  expect(queued.chapters.filter((c: { active: boolean }) => c.active).map((c: { number: number }) => c.number)).toEqual([1, 3, 42]);
  await button("Enable automatic downloads").tap();
  await expect(button("Switch to manual")).toBeEnabled();
  await button("Pause downloads").tap();
  await expect(button("Resume downloads")).toBeEnabled();
  await page.reload();
  await lookup();
  await expect(button("Resume downloads")).toBeEnabled();
  await expect(button("Download missing")).toHaveCount(0);
  expect((await plan()).policy).toMatchObject({ enabled: false, mode: "automatic" });
  const csrf = (await (await page.request.get(api + "/session")).json()).data.csrf_token;
  const headers = { Origin: fixture.origin, "X-CSRF-Token": csrf };
  const held = await page.request.post(path, { headers, data: {
    action: "all", confirm: true, intent_id: "while-paused", plan_id: queued.plan_id,
  } });
  expect(held.status()).toBe(409);
  expect((await plan()).jobs).toEqual(queued.jobs);
  await button("Resume downloads").tap();
  await button("Switch to manual").tap();
  await expect(button("Enable automatic downloads")).toBeEnabled();
  expect((await plan()).policy).toMatchObject({ enabled: true, mode: "manual" });
  // Publish a synthetic inbox chapter out of band. The download panel
  // must refresh the actual reader and edition, even without a new lookup.
  const inspection = await page.request.post(api + "/library-browser/import-preview", { headers,
    data: { provider: "narou", source_id: "n1234a", name: "book" } });
  expect(inspection.status()).toBe(200);
  const preview = (await inspection.json()).data;
  expect(preview.edition_id).toBe(source.edition_id);
  const imported = await page.request.post(api + "/library-browser/import", { headers,
    data: { provider: "narou", source_id: "n1234a", language: source.language, title: source.title, name: "book",
      edition_id: source.edition_id, base_revision: preview.base_revision, preview_id: preview.preview_id } });
  const { revision_id: revision } = (await imported.json()).data;
  expect(revision).toHaveLength(64);
  await button("Refresh status").tap();
  await page.getByText("Source and revision details", { exact: true }).click();
  await expect(page.getByText("Revision: " + revision, { exact: false })).toBeVisible();
  await page.getByText("Chapter counts by source", { exact: true }).click();
  await expect(page.getByText(/n1234a: published 1 · downloaded 1/)).toBeVisible();
  await expect(page.getByRole("link", { name: /Read original/ })).toBeVisible();
  expect((await plan()).jobs).toHaveLength(1);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  await panel.screenshot({ path: info.outputPath("fixture-catalog.png") });
  await page.getByRole("link", { name: /Read original/ }).tap();
  await expect(page.locator("article")).toContainText("第一章");
});
