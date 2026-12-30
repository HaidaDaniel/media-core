import { expect, test, type Page } from "@playwright/test";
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
  const inspection = await page.request.post(fixture.origin + "/api/v1/library-browser/import-preview", {
    headers: { Origin: fixture.origin, "X-CSRF-Token": csrf },
    data: { provider: "narou", source_id: "n1234a", name: "book" },
  });
  expect(inspection.status()).toBe(200);
  const preview = (await inspection.json()).data;
  expect(preview.edition_id).toBe(edition);
  const published = await page.request.post(fixture.origin + "/api/v1/library-browser/import", {
    headers: { Origin: fixture.origin, "X-CSRF-Token": csrf }, data: {
      name: "book", provider: "narou", source_id: "n1234a", title: "Original title", language: "ja-JP",
      edition_id: edition, base_revision: preview.base_revision, preview_id: preview.preview_id,
    },
  });
  expect((await published.json()).ok).toBe(true);
  await page.reload();
  const open = () => page.getByText("Sources and monitoring", { exact: true }).tap();
  await open();
  await button("Pause monitoring").tap();
  await expect(page.getByText("Watcher · paused")).toBeVisible();
  await expect(button("Check now")).toBeDisabled();
  await page.reload();
  await open();
  await button("Resume monitoring").tap();
  await page.getByLabel("Interval in seconds").fill("7200");
  await button("Set interval").tap();
  await expect(page.getByText("Checks every 7200 seconds")).toBeVisible();
  await checkOneWatch(page);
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
  const panels = page.locator(".watch-panel");
  await expect(panels).toHaveCount(2);
  for (const panel of await panels.all()) {
    await expect(panel).toBeVisible();
    expect(await panel.evaluate(e => e.scrollWidth <= e.clientWidth + 1)).toBe(true);
  }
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

async function checkOneWatch(page: Page) {
  const check = page.getByRole("button", { name: "Check now" });
  const refresh = page.getByRole("button", { name: "Refresh status" });
  fixture.state = "no-scan";
  await refresh.tap();
  await expect(page.getByText(/Manual checks are unavailable/)).toBeVisible();
  await expect(check).toBeDisabled();
  expect(fixture.scans).toBe(0);

  fixture.state = "lose-scan";
  await refresh.tap();
  await expect(check).toBeEnabled();
  const request = page.waitForRequest(r => r.method() === "POST" && r.url().endsWith("/watch/n1234a"));
  await check.tap();
  expect((await request).postDataJSON()).toEqual({ action: "scan", revision: expect.any(Number) });
  await expect(page.getByText(/Scan outcome unknown/)).toBeVisible();
  await expect(page.getByText(/Last success ·/)).not.toContainText("Unknown");
  await expect(check).toBeDisabled();
  fixture.state = "available";
  await refresh.tap();
  await expect(page.getByText(/Scan outcome unknown/)).toHaveCount(0);
  expect(fixture.scans).toBe(1);

  await expect(page.getByText(/last check lost its reply/)).toBeVisible();
  await page.getByRole("button", { name: "Review previous check" }).tap();
  await expect(page.getByText(/Scan outcome unknown/)).toBeVisible();
  await expect(check).toBeDisabled();
  expect(fixture.scans).toBe(1);
  await refresh.tap();
  await expect(check).toBeEnabled();
  await expect(page.getByText(/last check lost its reply/)).toHaveCount(0);
  expect(fixture.scans).toBe(1);

  let release!: () => void;
  fixture.scanGate = new Promise<void>(r => { release = r; });
  try {
    await check.tap();
    await expect.poll(() => fixture.scans).toBe(2);
    await expect(check).toBeDisabled();
    await check.evaluate(button => (button as HTMLButtonElement).click());
  } finally { release(); }
  await expect(page.getByText(/Partial catalog/)).toBeVisible();
  await expect(page.getByText(/Next manual check/)).toBeVisible();
  await refresh.tap();
  await expect(page.getByText(/Partial catalog/)).toHaveCount(0);
  await expect(page.getByText(/Next manual check/)).toBeVisible();
  await expect(check).toBeDisabled();
  expect(fixture.scans).toBe(2);
}
