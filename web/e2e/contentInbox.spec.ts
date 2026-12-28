import { expect, test } from "@playwright/test";
import { WatchFixture } from "./watchFixture";

const fixture = new WatchFixture();
test.beforeAll(async ({ request }) => {
  test.setTimeout(180_000);
  await fixture.start(request);
});
test.afterAll(async () => { await fixture.stop(); });
test.use({ viewport: { width: 360, height: 740 } });

test("inbox confirmation pins bytes and edition, handles replacement and replays once", async ({ page }, info) => {
  await fixture.login(page);
  const button = (name: string) => page.getByRole("button", { name, exact: true });
  const api = fixture.origin + "/api/v1";
  const csrf = (await (await page.request.get(api + "/session")).json()).data.csrf_token;
  const headers = { Origin: fixture.origin, "X-CSRF-Token": csrf };
  const title = "Fixture · Local inbox";
  const book = await page.request.post(api + "/works", { headers, data: {
    request_id: "staged-entry", titles: [{ text: title, language: "ja", kind: "original", preferred: true, provenance: "manual" }],
    kind: "web_novel", language: "ja",
  } });
  const { edition_id } = (await book.json()).data;
  const target = { provider: "local", source_id: "stage-1" };
  const bind = await page.request.post(api + "/library-browser/sources", {
    headers, data: { ...target, title, language: "ja", edition_id },
  });
  expect((await bind.json()).ok).toBe(true);
  const path = api + "/library-browser/import";
  const source = async () => (await (await page.request.get(api + "/library-browser/sources/local/stage-1")).json()).data;
  const writes: unknown[] = [];
  page.on("request", request => {
    if (request.url() === path) writes.push(request.postDataJSON());
  });
  await page.goto(fixture.origin + "/content");
  await page.getByText("Advanced tools and connections", { exact: true }).click();
  await page.getByLabel("Provider", { exact: true }).fill("local");
  await page.getByLabel("Source id", { exact: true }).fill("stage-1");
  await button("Find source").click();
  await page.getByText("Source and revision details", { exact: true }).click();
  await expect(page.getByText(/Revision: none/)).toBeVisible();
  const name = page.getByLabel("Inbox entry name");
  const inspect = async () => {
    const ready = page.waitForResponse(r => r.url() === path + "-preview");
    await button("Preview entry").click();
    const view = (await (await ready).json()).data;
    expect(view).toMatchObject({ ...target, edition_id, base_revision: "", chapters: 1 });
    expect(view.preview_id).toMatch(/^[0-9a-f]{64}$/);
    await expect(button("Confirm import")).toBeEnabled();
    return view.preview_id;
  };
  await name.fill("book");
  const id = await inspect();
  await name.fill("another");
  await expect(button("Confirm import")).toHaveCount(0);
  expect(writes).toEqual([]);
  await name.fill("book");
  expect(await inspect()).toBe(id);
  // Same filename, size and chapter number. No change to the browser form.
  fixture.replaceInboxChapter("第二章");
  const rejected = page.waitForResponse(r => r.url() === path);
  await button("Confirm import").click();
  expect((await rejected).status()).toBe(409);
  await expect(page.getByRole("alert")).toContainText(/staged file.*preview again/);
  await expect(button("Confirm import")).toHaveCount(0);
  expect((await source()).revisions).toHaveLength(0);
  await page.screenshot({ path: info.outputPath("replaced.png") });

  const fresh = await inspect();
  expect(fresh).not.toBe(id);
  const payload = (preview_id: string) => ({
    ...target, edition_id, name: "book", preview_id, base_revision: "",
    language: "ja", title, dry_run: false, override_duplicates: false,
  });
  await button("Confirm import").evaluate((b: HTMLButtonElement) => { b.click(); b.click(); });
  await expect(page.getByText(/Imported revision/)).toBeVisible();
  await expect(page.getByRole("link", { name: /Read original/ })).toBeVisible();
  expect(writes).toEqual([payload(id), payload(fresh)]);
  const revision = (await source()).source.current_revision;
  const replay = await page.request.post(path, { headers, data: payload(fresh) });
  expect((await replay.json()).data).toMatchObject({ status: "already_present", revision_id: revision });
  expect((await source()).revisions).toHaveLength(1);
  await page.reload();
  await page.getByText("Advanced tools and connections", { exact: true }).click();
  await page.getByLabel("Provider", { exact: true }).fill("local");
  await page.getByLabel("Source id", { exact: true }).fill("stage-1");
  await button("Find source").click();
  await page.getByRole("link", { name: /Read original/ }).click();
  await expect(page.locator("article")).toContainText("第二章");
});
