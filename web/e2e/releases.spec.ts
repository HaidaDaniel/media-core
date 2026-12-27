import { expect, test } from "@playwright/test";
import { WatchFixture } from "./watchFixture";

const fixture = new WatchFixture();
test.beforeAll(async ({ request }) => {
  test.setTimeout(180_000);
  await fixture.start(request);
});
test.afterAll(async () => { await fixture.stop(); });
test.use({ viewport: { width: 360, height: 740 } });

test("two producers share a publication id, event 51, rebind, revoke and preserve reading", async ({ page }, info) => {
  await fixture.login(page);
  const api = fixture.origin + "/api/v1";
  const get = async (path: string) => {
    const response = await page.request.get(api + path);
    expect(response.status(), path).toBe(200);
    return (await response.json()).data;
  };
  const csrf = (await get("/session")).csrf_token;
  const post = async (path: string, data: unknown) => {
    const response = await page.request.post(api + path, { data, headers: { Origin: fixture.origin, "X-CSRF-Token": csrf } });
    const body = await response.json();
    expect(body.ok, JSON.stringify(body.error)).toBe(true);
    return body.data;
  };
  const button = (name: string) => page.getByRole("button", { name, exact: true });
  const book = async (name: string) => post("/works", {
    request_id: "fixture-" + name, kind: "web_novel", language: "ru",
    titles: [{ text: name, language: "ru", kind: "original", preferred: true, provenance: "manual" }],
  });
  const first = await book("First");
  const second = await book("Second");
  const edition = "/editions/" + first.edition_id;
  const before = await post(edition + "/progress", {
    request_id: "test-42", unit: "chapter", position: "42", expected_revision: (await get(edition)).revision,
  });
  expect(before.progress.chapter.position).toBe("42");
  const producer = "local+watch & archive";
  const primary = "release-watcher";
  const publication = "same/ID?key=1+2";
  const event = (number: number) => ({
    schema_version: "1.0", event_type: "release.added", event_id: "evt_" + String(number).padStart(3, "0"),
    publication_id: publication, release_number: String(number), release_title: "Installment " + number,
  });
  async function seed(namespace: string, events: unknown[]) {
    const data = await post("/imports/releases?" + new URLSearchParams({ namespace }),
      { schema_version: "1.0", ok: true, data: { events } });
    expect(data.items.map((i: { status: string }) => i.status)).toEqual(events.map(() => "imported"));
  }
  await seed(producer, Array.from({ length: 51 }, (_, i) => event(i + 1)));
  await seed(primary, [event(52), { ...event(53), publication_id: undefined }]);
  const active = async (namespace: string) =>
    (await get("/releases/bindings?" + new URLSearchParams({ namespace, publication }))).active;
  const writes: unknown[] = [];
  page.on("request", req => {
    if (req.method() !== "GET" && req.url().startsWith(api + "/releases/bindings")) {
      writes.push({ method: req.method(), data: req.postDataJSON() });
    }
  });
  const pending = page.locator(".activity-imports");
  const bind = async (number: number, id: string) => {
    const row = pending.getByRole("listitem").filter({ hasText: "Installment " + number });
    await row.getByLabel("Edition id").fill(id);
    await row.getByRole("button", { name: "Bind" }).click();
  };
  await page.goto(fixture.origin + "/activity");
  await expect(pending.getByText("53 pending imports")).toBeVisible();
  await button("Next imports").click();
  await expect(pending.getByText("#51 · Installment 51")).toBeVisible();
  await expect(pending.getByText("evt_053")).toBeVisible();
  await expect(pending.getByRole("button", { name: "Bind" })).toHaveCount(2);
  await bind(52, second.edition_id);
  await expect(pending.getByText("52 pending imports")).toBeVisible();
  await expect(page.locator(".activity-row").filter({ hasText: "imported release" })).toHaveCount(1);
  expect(await active(producer)).toBeNull();
  const original = await active(primary);
  expect(original.edition_id).toBe(second.edition_id);
  await button("Next imports").click();
  await bind(51, first.edition_id);
  await expect(pending.getByText("1 pending import")).toBeVisible();
  expect(await active(producer)).toMatchObject({ edition_id: first.edition_id });
  expect(await active(primary)).toEqual(original);
  await page.reload();
  await expect(pending.getByText("evt_053")).toBeVisible();
  await expect(pending.getByLabel("Edition id")).toHaveCount(0);

  await page.goto(fixture.origin + "/works/" + first.work_id);
  const projection = page.locator(".work-releases");
  await expect(projection.getByText("51 releases")).toBeVisible();
  await button("Next releases").click();
  await expect(projection.getByText("#51 · Installment 51")).toBeVisible();
  await button("Rebind").click();
  const dialog = page.getByRole("dialog");
  await expect(dialog).toContainText(producer);
  await dialog.getByLabel("New edition id").fill(second.edition_id);
  await expect(button("Confirm rebind")).toBeEnabled();
  // Change the binding twice from a different client before confirmation.
  for (const dst of [second.edition_id, first.edition_id]) {
    await post("/releases/bindings/rebind", { request_id: "change-" + dst,
      namespace: producer, publication_id: publication, edition_id: dst });
  }
  await button("Confirm rebind").click();
  await expect(dialog.getByRole("alert")).toContainText("binding changed");
  await expect(button("Confirm rebind")).toBeDisabled();
  expect(writes).toHaveLength(2);
  await button("Cancel").click();
  await button("Refresh releases").click();
  await button("Next releases").click();
  await button("Rebind").click();
  await dialog.getByLabel("New edition id").fill(second.edition_id);
  await expect(dialog.getByText(second.edition_id, { exact: true })).toBeVisible();
  expect(await dialog.evaluate(el => el.scrollWidth <= el.clientWidth)).toBe(true);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
  await page.screenshot({ path: info.outputPath("rebind.png") });
  await button("Confirm rebind").click();
  await expect(projection.getByText(/No imported releases/)).toBeVisible();
  expect(await active(primary)).toEqual(original);
  expect(await active(producer)).toMatchObject({ edition_id: second.edition_id });

  await page.goto(fixture.origin + "/works/" + second.work_id);
  await expect(projection.getByText("52 releases")).toBeVisible();
  await button("Next releases").click();
  const row = projection.getByRole("listitem").filter({ hasText: producer });
  await row.getByRole("button", { name: "Revoke" }).click();
  await expect(dialog).toContainText(publication);
  await page.keyboard.press("Escape");
  await expect(dialog).toHaveCount(0);
  expect(writes).toHaveLength(3);
  await row.getByRole("button", { name: "Revoke" }).click();
  await button("Confirm revoke").click();
  await expect(projection.getByText("1 release", { exact: true })).toBeVisible();
  await page.reload();
  await expect(projection.getByText("#52 · Installment 52")).toBeVisible();
  expect(await active(primary)).toEqual(original);
  expect(await active(producer)).toBeNull();
  expect((await get("/pending-imports")).total).toBe(52);
  expect((await get(edition)).progress).toEqual(before.progress);
  expect((await get(edition)).revision).toBe(before.revision);
  const mutation = (namespace: string, edition_id?: string) => ({
    method: edition_id ? "POST" : "DELETE",
    data: { request_id: expect.any(String), namespace, publication_id: publication, ...(edition_id ? { edition_id } : {}) },
  });
  expect(writes).toEqual([mutation(primary, second.edition_id), mutation(producer, first.edition_id),
    mutation(producer, second.edition_id), mutation(producer)]);

  await test.step("distinguish whitespace in names without rewriting wire values", async () => {
    const target = await book("Labels");
    const pairs = [
      { namespace: primary, publication_id: "volume 1" },
      { namespace: primary + " ", publication_id: "volume 1" },
      { namespace: primary, publication_id: "volume  1" },
    ];
    for (const [index, pair] of pairs.entries()) {
      await seed(pair.namespace, [{ ...event(54), event_id: "label-" + index, publication_id: pair.publication_id }]);
    }
    await page.goto(fixture.origin + "/activity");
    const choices = pending.getByRole("listitem").filter({ hasText: "Installment 54" });
    for (const [i, pair] of pairs.entries()) {
      await button("Next imports").click();
      await expect(choices).toHaveCount(pairs.length - i);
      expect(new Set(await choices.allInnerTexts()).size).toBe(pairs.length - i);
      await choices.first().getByLabel("Edition id").fill(target.edition_id);
      await choices.first().getByRole("button", { name: "Bind" }).click();
      await expect(pending.getByText((54 - i) + " pending imports")).toBeVisible();
      expect(writes.at(-1)).toMatchObject({ method: "POST", data: { ...pair, edition_id: target.edition_id } });
    }
    await page.goto(fixture.origin + "/works/" + target.work_id);
    await expect(projection.getByText("3 releases")).toBeVisible();
    const rows = projection.getByRole("listitem");
    // Exclude timestamps from the comparison.
    const labels = await rows.evaluateAll(items => items.map(row =>
      Array.from(row.querySelectorAll(".login-hint")).slice(0, 2).map(el => (el as HTMLElement).innerText).join("|")));
    expect(new Set(labels).size).toBe(3);
    const confirmations = new Set<string>();
    for (let i = 0; i < 3; i++) {
      await button("Revoke").nth(i).click();
      await expect(button("Confirm revoke")).toBeEnabled();
      confirmations.add(await dialog.innerText());
      await button("Cancel").click();
    }
    expect(confirmations.size).toBe(3);
    expect(writes).toHaveLength(7);
  });
});
