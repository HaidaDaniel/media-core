import { expect, test } from "@playwright/test";
import { WatchFixture } from "./watchFixture";

let fixture: WatchFixture;
test.beforeAll(async ({ request }) => {
  test.setTimeout(180_000);
  fixture = new WatchFixture();
  await fixture.start(request);
});
test.afterAll(async () => { await fixture.stop(); });
test.use({ viewport: { width: 360, height: 740 }, hasTouch: true });

test("Narou preview, one confirmed watch and retained original after disconnect", async ({ page }, info) => {
  await fixture.login(page);
  const button = (name: string) => page.getByRole("button", { name, exact: true });
  await page.goto(fixture.origin + "/add");
  await page.getByText("Add a Narou book", { exact: true }).tap();
  await page.getByLabel("Narou book URL").fill("https://ncode.syosetu.com/N1234A");
  await page.getByLabel("Book title").fill("Original title");
  await button("Preview source").tap();
  await expect(page.getByText("https://ncode.syosetu.com/n1234a/", { exact: true })).toBeVisible();
  expect(fixture.adds).toBe(0);
  await page.screenshot({ path: info.outputPath("preview.png") });
  await button("Save and monitor").tap();
  await expect(page.getByText(/Source saved/)).toBeVisible();
  expect(fixture.adds).toBe(1);
  await page.getByRole("link", { name: "Open work" }).tap();
  await page.waitForURL(/\/works\//);
  const edition = (await page.locator('a[href^="/editions/"]').first().getAttribute("href"))!.split("/").pop()!;
  const csrf = (await (await page.request.get(fixture.origin + "/api/v1/session")).json()).data.csrf_token;
  // Change the local metadata explicitly. Importing chapter bytes alone
  // preserves the existing binding and its original language.
  const updated = await page.request.post(fixture.origin + "/api/v1/library-browser/sources", {
    headers: { Origin: fixture.origin, "X-CSRF-Token": csrf }, data: {
      provider: "narou", source_id: "n1234a", edition_id: edition, title: "Original title", language: "ja-JP",
    },
  });
  expect((await updated.json()).data.language).toBe("ja-JP");
  const published = await page.request.post(fixture.origin + "/api/v1/library-browser/import", {
    headers: { Origin: fixture.origin, "X-CSRF-Token": csrf }, data: {
      name: "book", provider: "narou", source_id: "n1234a", title: "Original title", language: "ja-JP",
    },
  });
  expect((await published.json()).ok).toBe(true);
  await page.reload();
  const open = () => page.getByText("Sources and monitoring", { exact: true }).tap();
  await open();
  await button("Pause monitoring").tap();
  await expect(page.getByText("Watcher · paused")).toBeVisible();
  await page.reload();
  await open();
  await button("Resume monitoring").tap();
  await page.getByLabel("Interval in seconds").fill("7200");
  await button("Set interval").tap();
  await expect(page.getByText("Checks every 7200 seconds")).toBeVisible();
  await page.getByText("Connect a Narou source", { exact: true }).tap();
  await page.getByLabel("Narou book URL").fill("https://ncode.syosetu.com/n1234a/");
  await page.getByLabel("Book title").fill("Should not replace");
  await button("Preview source").tap();
  await expect(page.getByText("Watch linked · n1234a")).toBeVisible();
  await expect(button("Save and monitor")).toHaveCount(0);
  await expect(page.getByText("Original title · ja-JP")).toBeVisible();
  await page.getByText("Connect a Narou source", { exact: true }).tap();
  await page.getByLabel("Source n1234a", { exact: true }).scrollIntoViewIfNeeded();
  await page.screenshot({ path: info.outputPath("monitoring.png") });
  expect(await page.locator(".watch-panel").evaluate(e => e.scrollWidth <= e.clientWidth + 1)).toBe(true);
  await button("Disconnect").tap();
  await button("Confirm disconnect").tap();
  await expect(page.getByText(/Disconnected · content retained/)).toBeVisible();
  await page.reload();
  await open();
  await expect(button("Reconnect watch")).toBeVisible();
  const data = (await (await page.request.get(fixture.origin + "/api/v1/library-browser/editions/" + edition)).json()).data;
  expect(data.sources).toHaveLength(1);
  expect(data.sources[0].source).toMatchObject({ title: "Original title", language: "ja-JP" });
  expect(fixture.adds).toBe(1);
  expect(fixture.changes).toBe(3);
  await page.getByRole("link", { name: /Read original/ }).tap();
  await expect(page.locator("article")).toContainText("第一章");
});

test("monitoring outage and permission denial still allow local storage", async ({ page }) => {
  await fixture.login(page);
  fixture.state = "denied";
  await page.goto(fixture.origin + "/add");
  await page.getByText("Add a Narou book", { exact: true }).tap();
  await page.getByLabel("Narou book URL").fill("https://ncode.syosetu.com/n3456a/");
  await page.getByLabel("Book title").fill("Second book");
  await page.getByRole("button", { name: "Preview source" }).tap();
  await expect(page.getByText(/Source access is not approved/)).toBeVisible();
  fixture.state = "offline";
  await page.getByRole("button", { name: "Preview source" }).tap();
  await expect(page.getByText(/Release Watcher is unavailable/)).toBeVisible();
  await page.getByRole("button", { name: "Save locally" }).tap();
  await page.getByRole("link", { name: "Open work" }).tap();
  await page.getByText("Sources and monitoring", { exact: true }).tap();
  await expect(page.getByText("Saved locally", { exact: true })).toBeVisible();
  fixture.state = "available";
});
