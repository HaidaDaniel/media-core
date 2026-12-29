import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, it, expect, vi } from "vitest";
import { MemoryRouter } from "react-router-dom";
import { WatchOverviewPage, WorkWatchPanel } from "./WatchHistory";

afterEach(() => { cleanup(); vi.unstubAllGlobals(); });
const reply = (data: unknown) => new Response(JSON.stringify({ ok: true, data }));
const source = { work_id: "a", source_id: "n1111a", watch_id: "s", edition_id: "ed" };

it("distinguishes unlinked watches and a truncated list", async () => {
  vi.stubGlobal("fetch", vi.fn().mockResolvedValueOnce(reply({ total: 201, truncated: true, items: [
    { id: "s", work_id: "a", title: "Book", source: "Narou", enabled: true },
    { id: "x", title: "Elsewhere", source: "RSS", enabled: false },
  ] })));
  render(<MemoryRouter><WatchOverviewPage /></MemoryRouter>);
  expect((await screen.findByRole("link", { name: "Book" })).getAttribute("href")).toBe("/works/a#watch");
  expect(screen.getByText(/Показаны первые/)).toBeTruthy();
  expect(screen.getByText(/Без связи/)).toBeTruthy();
  expect(screen.queryByRole("link", { name: "Elsewhere" })).toBeNull();
});

it("loads the log on demand, without scanning, and discards another work's result", async () => {
  const api = vi.fn().mockResolvedValueOnce(reply({ ...source, enabled: true, chapter: { number: 210 },
    scans: [{ result: "unchanged", finished_at: "2026-12-29T04:19:33Z", events_created: 0 }],
  })).mockResolvedValueOnce(reply({ ...source, work_id: "bad", scans: [], chapter: { number: 100 } }));
  vi.stubGlobal("fetch", api);
  render(<MemoryRouter><WorkWatchPanel sources={[source]} expanded={false} /></MemoryRouter>);
  expect(api).not.toHaveBeenCalled();
  fireEvent.click(screen.getByText("Последняя глава и журнал"));
  await screen.findByText("№ 210");
  expect(screen.getByText("Без изменений")).toBeTruthy();
  const [url, init] = api.mock.calls[0]!;
  expect(url).toBe("/api/v1/library-browser/editions/ed/watch/n1111a/history");
  expect(init.method ?? "GET").toBe("GET");
  fireEvent.click(screen.getByText("Обновить статус"));
  await screen.findByRole("alert");
  expect(screen.queryByText("№ 100")).toBeNull();
  expect(screen.queryByText("№ 210")).toBeNull();
});

it("does not report an outage as an empty list", async () => {
  vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new Error("private transport error")));
  render(<MemoryRouter><WatchOverviewPage /></MemoryRouter>);
  await screen.findByRole("alert");
  expect(screen.queryByText(/private transport error|Подписок пока нет/)).toBeNull();
});

it("shows a removed watch and a missing log, clearing its chapter if the next read fails", async () => {
  const time = "2026-12-01T04:01:00Z";
  vi.stubGlobal("fetch", vi.fn()
    .mockResolvedValueOnce(reply({ ...source, checked_at: time, removed_at: time, scans: [], chapter: { number: 21 } }))
    .mockRejectedValueOnce(new Error("unavailable")));
  const view = () => <MemoryRouter><WorkWatchPanel sources={[{ ...source }]} expanded /></MemoryRouter>;
  const { rerender } = render(view());
  await screen.findByText("№ 21");
  expect(screen.getByText("Подписка снята")).toBeTruthy();
  expect(screen.getByText("Записи журнала недоступны.")).toBeTruthy();
  expect(screen.queryByText("На паузе")).toBeNull();
  rerender(view());
  await screen.findByRole("alert");
  expect(screen.queryByText("№ 21")).toBeNull();
});
