import { expect, test } from "@playwright/test";
import { WatchFixture } from "./watchFixture";

const fixture = new WatchFixture();
test.beforeAll(async ({ request }) => {
  test.setTimeout(180_000);
  await fixture.start(request);
});
test.afterAll(async () => { await fixture.stop(); });
test.use({ viewport: { width: 360, height: 740 }, hasTouch: true });

test("pick a local book by label, create an edition, return from Work and update its local copy", async ({ page }, info) => {
  await fixture.login(page);
  await page.goto(fixture.origin + "/content");
  const button = (name: string) => page.getByRole("button", { name, exact: true });
  const link = (name: string) => page.getByRole("link", { name, exact: true });
  await expect(link("Choose a staged book")).toBeVisible({ timeout: 2000 });
  const writes: Record<string, unknown>[] = [];
  const creates: Record<string, unknown>[] = [];
  const api = fixture.origin + "/api/v1";
  page.on("request", req => {
    if (req.url() === api + "/library-browser/import") writes.push(req.postDataJSON());
    if (req.url() === api + "/works" && req.method() === "POST") creates.push(req.postDataJSON());
  });
  // Lose the responses only after the real service persisted both changes.
  for (const path of ["/works", "/library-browser/sources"]) {
    await page.route(api + path, async route => {
      const result = await route.fetch();
      expect(result.ok()).toBe(true);
      await route.abort("connectionreset");
    }, { times: 1 });
  }
  await link("Choose a staged book").tap();
  await expect(page.getByLabel(/Source id|Edition id|Inbox entry name/)).toHaveCount(0);
  await button("Choose book").tap();
  await expect(page.getByText("Choose an edition")).toBeVisible();
  await button("New book").tap();
  await page.getByLabel("Book title").fill("Local on mobile");
  await page.getByLabel("Book language").fill("uk");
  await button("Check for matches").tap();
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  await page.screenshot({ path: info.outputPath("add.png"), fullPage: true });
  await button("Create book").tap();
  await expect(page.getByRole("alert")).toContainText("unconfirmed");
  await button("Retry book creation").tap();
  await button("Create local source").tap();
  await button("Preview for this edition").tap();
  await button("Confirm import").tap();
  await expect(page.getByText(/Imported revision/)).toBeVisible();
  await expect(page.getByRole("link", { name: /Read original/ })).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  await page.screenshot({ path: info.outputPath("created.png") });
  expect(creates).toHaveLength(2);
  expect(creates[0]).toEqual(creates[1]);
  expect(writes).toHaveLength(1);
  expect(writes[0]).not.toHaveProperty("name");
  expect(writes[0]).toMatchObject({ provider: "local", entry_handle: expect.stringMatching(/^[0-9a-f]{64}$/) });
  const work = await link("Back to work").getAttribute("href");
  const edition = await link("Open edition").getAttribute("href");
  const content = await link("Open imported content").getAttribute("href");
  const lookup = async () => (await (await page.request.get(api + "/library-browser" + edition)).json()).data;
  const first = await lookup();
  expect(first.sources).toHaveLength(1);
  expect(first.sources[0].revisions).toHaveLength(1);
  expect(first.sources[0].source.source.id).toBe(writes[0]?.source_id);
  await link("Open imported content").tap();
  await expect(page.getByRole("link", { name: /Read original/ })).toBeVisible();
  await expect(link("Back to work")).toHaveAttribute("href", work!);
  await link("Back to work").tap();
  const open = page.getByRole("link", { name: /Open content ·/ });
  await expect(open).toHaveAttribute("href", content!);
  const attach = await link("Attach a staged book").getAttribute("href");
  await open.tap();
  await expect(page.getByLabel("Source id", { exact: true })).toHaveValue(first.sources[0].source.source.id);
  await expect(link("Choose a staged book")).toHaveAttribute("href", attach!);
  await link("Choose a staged book").tap();
  await expect(button("Choose book")).toBeVisible();
  await link("Open edition").tap();
  await expect(open).toHaveAttribute("href", content!);
  await expect(link("Attach a staged book")).toHaveAttribute("href", attach!);
  await link("Attach a staged book").tap();
  await button("Choose book").tap();
  const useCopy = page.getByRole("button", { name: /Use local copy/ });
  await useCopy.tap();
  await button("Preview for this edition").tap();
  await expect(button("Confirm import")).toBeVisible();
  await button("Change local source").tap();
  await expect(button("Confirm import")).toHaveCount(0);
  await useCopy.tap();
  await button("Preview for this edition").tap();
  await expect(button("Confirm import")).toBeVisible();
  fixture.replaceInboxChapter("第二章");
  await button("Confirm import").tap();
  await expect(page.getByRole("alert")).toContainText("preview again");
  await expect(button("Confirm import")).toHaveCount(0);
  expect((await lookup()).sources[0].revisions).toHaveLength(1);
  await button("Change staged book").tap();
  await button("Choose book").tap();
  await useCopy.tap();
  await button("Preview for this edition").tap();
  await button("Confirm import").tap();
  await expect(link("Open imported content")).toHaveAttribute("href", content!);
  const changed = await lookup();
  expect(changed.sources).toHaveLength(1);
  expect(changed.sources[0].revisions).toHaveLength(2);
  expect(changed.sources[0].source.current_revision).not.toBe(first.sources[0].source.current_revision);
  await link("Open imported content").tap();
  await page.getByRole("link", { name: /Read original/ }).tap();
  await expect(page.locator("article")).toContainText("第二章");

  // A possible title match may lead back to an existing edition. No
  // implicit distinct-work creation or source merge, even after a retry.
  fixture.stageLocalText("Local on mobile\nthird");
  await page.goto(fixture.origin + "/content?inbox=1");
  await button("Choose 追加.txt").tap();
  await button("New book").tap();
  await page.getByLabel("Book language").fill("uk");
  await button("Check for matches").tap();
  await expect(button("Create a distinct book")).toBeVisible();
  await button("Search this title").tap();
  await button("Search books").tap();
  await page.getByRole("button", { name: /Choose Local on mobile/ }).tap();
  await expect(link("Open edition")).toHaveAttribute("href", edition!);
  await useCopy.tap();
  await button("Preview for this edition").tap();
  await expect(button("Confirm import")).toBeDisabled();
  await expect(page.getByText(/name withheld/)).toHaveCount(2);
  expect(await page.locator("body").textContent()).not.toMatch(/\.hidden|\u202e/);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  await page.screenshot({ path: info.outputPath("duplicate.png"), fullPage: true });
  await page.getByLabel("Override duplicate detection").check();
  await expect(button("Confirm import")).toBeEnabled();
  await button("Change edition").tap();
  await expect(button("Confirm import")).toHaveCount(0);
  expect(writes).toHaveLength(3);
  expect(creates).toHaveLength(2);
  expect((await lookup()).sources).toHaveLength(1);

  await page.goto(fixture.origin + "/content");
  await page.getByLabel("Search book titles").fill("Local on mobile");
  await button("Search books").tap();
  await page.getByRole("button", { name: /Choose Local on mobile/ }).tap();
  await page.getByRole("button", { name: /Open Local on mobile/ }).tap();
  await page.getByRole("link", { name: /Read original/ }).tap();
  await expect(page.locator("article")).toContainText("第二章");

  await page.goto(fixture.origin + content!.replace(/work=[^&]+/, "work=wrong-work"));
  await expect(page.getByRole("alert")).toContainText("no longer matches");
  await expect(page.getByLabel("Source id", { exact: true })).toHaveValue("");
  await expect(page.getByRole("link", { name: /Read original/ })).toHaveCount(0);
  await page.goto(fixture.origin + content + "&source=wrong");
  await expect(page.getByRole("alert")).toContainText("Invalid content link");
});

test("search by alias and open the intended edition without pasting IDs", async ({ page }, info) => {
  await fixture.login(page);
  const api = fixture.origin + "/api/v1";
  const csrf = (await (await page.request.get(api + "/session")).json()).data.csrf_token;
  const post = async (path: string, data: object) => {
    const response = await page.request.post(api + path, { headers: { Origin: fixture.origin, "X-CSRF-Token": csrf }, data });
    const body = await response.json();
    expect(body.ok, path + ": " + JSON.stringify(body.error)).toBe(true);
    return body.data;
  };
  const title = { text: "Wind over water", language: "en", kind: "original", preferred: true, provenance: "manual" };
  const book = await post("/works", { request_id: "picker-origin", kind: "book", language: "en",
    titles: [title, { text: "Ветер над водой", language: "ru", kind: "alias", preferred: false, provenance: "manual" }] });
  const second = { titles: [{ ...title, preferred: false }], kind: "web_novel", language: "uk" };
  const candidate = await post("/additions/resolve", { ...second, request_id: "picker-resolve" });
  const edition = await post("/works/" + book.work_id + "/editions", {
    ...second, request_id: "picker-addition", candidate_token: candidate.candidate_token,
  });
  const source = { provider: "local", source_id: "wind", edition_id: edition.edition_id, language: "uk", title: "Вітер над водою" };
  await post("/library-browser/sources", source);
  await post("/library-browser/sources", { ...source, source_id: "wind-2", title: "Інший текст" });
  await page.goto(fixture.origin + "/content");
  const search = page.getByLabel("Search book titles");
  await expect(search).toBeInViewport({ timeout: 2500 });
  expect(await search.evaluate(node => node.getBoundingClientRect().top)).toBeLessThan(370);
  await expect(page.getByRole("searchbox", { name: "Find in library" })).toBeHidden();
  await expect(page.getByLabel("Source id", { exact: true })).toBeHidden();
  await page.screenshot({ path: info.outputPath("content-home.png"), fullPage: true });
  const writes: string[] = [];
  page.on("request", r => { if (r.method() === "POST") writes.push(r.url()); });
  await search.fill("Ветер над водой");
  await search.press("Enter");
  const button = (name: RegExp) => page.getByRole("button", { name });
  await expect(button(/Choose Wind over water.*book.*en/)).toBeVisible();
  await button(/Choose Wind over water.*web novel.*uk/).tap();
  await expect(page.getByRole("link", { name: "Choose a staged book" })).toHaveAttribute("href", new RegExp("edition=" + edition.edition_id));
  await button(/Open Вітер над водою/).tap();
  await expect(page.getByRole("heading", { name: source.title })).toBeVisible();
  const text = page.getByLabel("Translated text");
  await text.fill("Unsaved paragraph");
  await button(/Open Інший текст/).tap();
  await expect(text).toHaveValue("Unsaved paragraph");
  await expect(page.getByRole("alert")).toContainText("original changed");
  await expect(button(/Import external translation/)).toBeDisabled();
  expect(writes).toEqual([]);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  await page.screenshot({ path: info.outputPath("choose-source.png"), fullPage: true });
});
