import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { MemoryRouter } from "react-router-dom";
import { QuickAddPage } from "../add/QuickAddPage";
import { WatchSources } from "./WatchSources";

afterEach(() => { cleanup(); vi.unstubAllGlobals(); });

const url = "https://ncode.syosetu.com/n1234a/";
const response = (data: unknown) => new Response(JSON.stringify({ ok: true, data }));
const book = { canonical_url: url, source_id: "n1234a", title: "Example", bound: false };

function start() {
  render(<MemoryRouter><QuickAddPage /></MemoryRouter>);
  fireEvent.click(screen.getByText("Add a Narou book"));
  fireEvent.change(screen.getByLabelText("Narou book URL"), { target: { value: url } });
  fireEvent.change(screen.getByLabelText("Book title"), { target: { value: book.title } });
  fireEvent.click(screen.getByRole("button", { name: "Preview source" }));
}

it("retains input on failed discovery and permits manual confirmation after denial", async () => {
  const api = vi.fn().mockRejectedValueOnce(new Error("offline"))
    .mockResolvedValueOnce(response({ ...book, issue: "watcher_policy_denied" }))
    .mockResolvedValueOnce(response({ ...book, bound: true, edition_id: "e1", work_id: "w1" }));
  vi.stubGlobal("fetch", api);
  start();
  expect((await screen.findByRole("alert")).textContent).toMatch(/unreachable/i);
  expect((screen.getByLabelText("Narou book URL") as HTMLInputElement).value).toBe(url);
  fireEvent.click(screen.getByRole("button", { name: "Preview source" }));
  await screen.findByText(/source access is not approved/i);
  expect(screen.queryByRole("button", { name: "Save and monitor" })).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "Save locally" }));
  await waitFor(() => expect(screen.getByRole("link", { name: "Open work" }).getAttribute("href")).toBe("/works/w1"));
  expect(JSON.parse(api.mock.calls[2][1].body)).toMatchObject({ url, monitor: false, expect_new: true });
});

it("keeps one request ID across ambiguous replies and pins the previewed watch", async () => {
  const api = vi.fn()
    .mockResolvedValueOnce(response({ ...book, remote: { enabled: true, watch_id: "existing" } }))
    .mockRejectedValueOnce(new Error("lost"))
    .mockResolvedValueOnce(response({ ...book, bound: true, work_id: "w1", edition_id: "e1", link: { owned: false } }));
  vi.stubGlobal("fetch", api);
  start();
  const submit = await screen.findByRole("button", { name: "Connect existing watch" });
  expect(api).toHaveBeenCalledTimes(1);
  fireEvent.click(submit);
  await screen.findByRole("alert");
  fireEvent.click(submit);
  await screen.findByText(/Source saved/);
  expect(api.mock.calls[1][1].body).toBe(api.mock.calls[2][1].body);
  expect(JSON.parse(api.mock.calls[2][1].body)).toMatchObject({ watch_id: "existing", monitor: true });
});

it("rechecks exact title candidates and aliases against the selected edition", async () => {
  const api = vi.fn()
    .mockResolvedValueOnce(response({ ...book, match: { outcome: "candidates", candidates: [{ work_id: "w1" }], candidate_token: "t" } }))
    .mockResolvedValueOnce(response({ id: "w1", titles: [{ text: "Example" }, { text: "Other name" }],
      editions: [{ id: "e2", kind: "book", language: "ja" }] }))
    .mockResolvedValueOnce(response({ ...book, edition_id: "e2", work_id: "w1" }));
  vi.stubGlobal("fetch", api);
  start();
  await screen.findByText(/Other name/);
  expect(screen.queryByText("Save locally")).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "Use book · ja" }));
  await screen.findByText("Use the selected edition");
  expect(api.mock.calls[2][0]).toBe("/api/v1/library-browser/watch/preview");
  expect(JSON.parse(api.mock.calls[2][1].body).edition_id).toBe("e2");
  expect(api).toHaveBeenCalledTimes(3);
});

it("requires a title when no metadata is available", async () => {
  vi.stubGlobal("fetch", vi.fn().mockResolvedValueOnce(response({ ...book, title: "" })));
  render(<MemoryRouter><QuickAddPage /></MemoryRouter>);
  fireEvent.click(screen.getByText("Add a Narou book"));
  fireEvent.change(screen.getByLabelText("Narou book URL"), { target: { value: url } });
  fireEvent.click(screen.getByRole("button", { name: "Preview source" }));
  await screen.findByText("Title needed");
  expect(screen.queryByText("Save locally")).toBeNull();
});

it("retains a separate-work decision when switching to local save after an outage", async () => {
  const api = vi.fn()
    .mockResolvedValueOnce(response({ ...book, match: { outcome: "candidates", candidates: [], candidate_token: "separate" } }))
    .mockResolvedValueOnce(response({ ...book, issue: "watcher_unavailable" }))
    .mockResolvedValueOnce(response({ ...book, edition_id: "new", work_id: "work", bound: true }));
  vi.stubGlobal("fetch", api);
  start();
  fireEvent.click(await screen.findByText("Create a separate work"));
  fireEvent.click(screen.getByText("Save and monitor"));
  await screen.findByText(/Release Watcher is unavailable/);
  fireEvent.click(screen.getByText("Save locally"));
  await screen.findByText(/Source saved/);
  expect(JSON.parse(api.mock.calls[2][1].body)).toMatchObject({ distinct_token: "separate", monitor: false });
});

const local = { ...book, bound: true, edition_id: "e1", work_id: "work" };
const sources = { edition: { id: "e1" }, sources: [{ source: {
  source_id: "row", source: { provider: "narou", id: "n1234a" }, edition_id: "e1", title: "Example", language: "ja",
} }] };
function openSources() {
  render(<WatchSources edition="e1" title="Example" />);
  fireEvent.click(screen.getByText("Sources and monitoring"));
}

it("pins the source in monitoring setup and rejects a mismatched preview", async () => {
  const api = vi.fn().mockResolvedValueOnce(response(sources)).mockResolvedValueOnce(response(local))
    .mockResolvedValueOnce(response({ ...local, source_id: "n9999a", canonical_url: url.replace("1234", "9999") }));
  vi.stubGlobal("fetch", api);
  openSources();
  fireEvent.click(await screen.findByText("Set up monitoring"));
  const section = within(screen.getByLabelText("Source n1234a"));
  expect((section.getByLabelText("Narou book URL") as HTMLInputElement).readOnly).toBe(true);
  fireEvent.click(section.getByText("Preview source"));
  await section.findByRole("alert");
  expect(section.queryByText("Start monitoring")).toBeNull();
  expect(api).toHaveBeenCalledTimes(3);
});

it("preserves an interval draft on failed update and refresh", async () => {
  const status = { ...local, link: { edition_id: "e1", source_id: "n1234a", owned: true, desired: "active", revision: 1 },
    remote: { enabled: true, interval_seconds: 3600 } };
  const api = vi.fn().mockResolvedValueOnce(response(sources)).mockResolvedValueOnce(response(status))
    .mockRejectedValueOnce(new Error("offline")).mockResolvedValueOnce(response(status));
  vi.stubGlobal("fetch", api);
  openSources();
  fireEvent.change(await screen.findByLabelText("Interval in seconds"), { target: { value: "7200" } });
  fireEvent.click(screen.getByText("Set interval"));
  await screen.findByRole("alert");
  fireEvent.click(screen.getByText("Refresh status"));
  await waitFor(() => expect(api).toHaveBeenCalledTimes(4));
  expect((await screen.findByLabelText("Interval in seconds") as HTMLInputElement).value).toBe("7200");
  expect(screen.getByText("Checks every 3600 seconds")).toBeTruthy();
});

it.each(["refresh first", "confirm first", "late error"])("keeps a confirmed watch after an overlapping status read (%s)", async order => {
  const current = { ...local, link: { owned: true, desired: "active", watch_id: "w", revision: 1 },
    remote: { enabled: true, interval_seconds: 3600 } };
  let read!: (value: Response) => void;
  let write!: (value: Response) => void;
  const refresh = new Promise<Response>(resolve => { read = resolve; });
  const confirm = new Promise<Response>(resolve => { write = resolve; });
  const api = vi.fn().mockResolvedValueOnce(response(sources)).mockResolvedValueOnce(response(local))
    .mockResolvedValueOnce(response(local)).mockImplementation((path: string) => path.endsWith("/confirm") ? confirm : refresh);
  vi.stubGlobal("fetch", api);
  openSources();
  fireEvent.click(await screen.findByText("Set up monitoring"));
  const section = within(screen.getByLabelText("Source n1234a"));
  fireEvent.click(section.getByText("Preview source"));
  const start = await section.findByText("Start monitoring");
  const update = section.getByText("Refresh status");
  if (order === "refresh first") fireEvent.click(update);
  fireEvent.click(start);
  if (order !== "refresh first") fireEvent.click(update);
  await waitFor(() => expect(api).toHaveBeenCalledTimes(5));
  await act(async () => { write(response(current)); await confirm; });
  await section.findByText("Watcher · active");
  await act(async () => { read(order === "late error" ? new Response("offline", { status: 503 }) : response(local)); await refresh; });
  expect(section.getByText("Watcher · active")).toBeTruthy();
  expect(section.queryByRole("alert")).toBeNull();
  expect(section.queryByText("Set up monitoring")).toBeNull();
  expect((section.getByText("Pause monitoring") as HTMLButtonElement).disabled).toBe(false);
});

it.each(["watcher_write_disabled", "watcher_unavailable"])("lists a new local source and preserves the warning after %s", async issue => {
  const api = vi.fn().mockResolvedValueOnce(response({ ...sources, sources: [] }))
    .mockResolvedValueOnce(response({ ...local, bound: false }))
    .mockResolvedValueOnce(response({ ...local, issue }))
    .mockResolvedValueOnce(response(sources)).mockResolvedValueOnce(response(local));
  vi.stubGlobal("fetch", api);
  openSources();
  fireEvent.change(await screen.findByLabelText("Narou book URL"), { target: { value: url } });
  fireEvent.click(screen.getByText("Preview source"));
  fireEvent.click(await screen.findByText("Save and monitor"));
  await screen.findByText("Set up monitoring");
  expect(screen.queryByText("No Narou sources connected.")).toBeNull();
  const setup = screen.getByText("Connect a Narou source").closest("details")!;
  expect(setup.open).toBe(true);
  expect(within(setup).getByText(/read-only|is unavailable/)).toBeTruthy();
  expect((within(setup).getByLabelText("Narou book URL") as HTMLInputElement).value).toBe(url);
  expect(api).toHaveBeenCalledTimes(5);
});

it("keeps the first interval draft while retrying a failed list refresh on a second save", async () => {
  const second = { ...local, canonical_url: url.replace("1234", "2345"), source_id: "n2345a" };
  const row = sources.sources[0].source;
  const both = { ...sources, sources: [...sources.sources, { source: { ...row, source_id: "row2", source: { ...row.source, id: second.source_id } } }] };
  let reads = 0;
  const api = vi.fn(async (path: string) => {
    if (path.endsWith("/editions/e1")) {
      reads++;
      if (reads === 2) return new Response("offline", { status: 503 });
      return response(reads === 1 ? sources : both);
    }
    if (path.endsWith("/preview")) return response({ ...second, bound: false });
    if (path.endsWith("/n1234a")) return response({ ...local, link: { desired: "active", owned: true },
      remote: { enabled: true, interval_seconds: 3600 } });
    return response(second);
  });
  vi.stubGlobal("fetch", api);
  openSources();
  fireEvent.change(await screen.findByLabelText("Interval in seconds"), { target: { value: "7200" } });
  fireEvent.click(screen.getByText("Connect a Narou source"));
  fireEvent.change(screen.getByLabelText("Narou book URL"), { target: { value: second.canonical_url } });
  fireEvent.click(screen.getByText("Preview source"));
  fireEvent.click(await screen.findByText("Save locally"));
  fireEvent.click(await screen.findByText("Retry sources"));
  await screen.findByLabelText("Source n2345a");
  expect((screen.getByLabelText("Interval in seconds") as HTMLInputElement).value).toBe("7200");
});

it.each(["", "Second title"])("does not reuse discovered metadata when changing books (%s)", async title => {
  const second = { ...book, canonical_url: url.replace("1234", "3456"), source_id: "n3456a", title };
  const api = vi.fn().mockResolvedValueOnce(response(local)).mockResolvedValueOnce(response(second))
    .mockResolvedValueOnce(response({ ...second, bound: true, edition_id: "e2", work_id: "w2" }));
  vi.stubGlobal("fetch", api);
  render(<MemoryRouter><QuickAddPage /></MemoryRouter>);
  fireEvent.click(screen.getByText("Add a Narou book"));
  const address = screen.getByLabelText("Narou book URL");
  fireEvent.change(address, { target: { value: url } });
  fireEvent.change(screen.getByLabelText("Watch ID"), { target: { value: "previous" } });
  fireEvent.click(screen.getByText("Preview source"));
  await screen.findByText("Saved locally · n1234a");
  expect((screen.getByLabelText("Book title") as HTMLInputElement).value).toBe(book.title);
  fireEvent.change(address, { target: { value: second.canonical_url } });
  fireEvent.click(screen.getByText("Preview source"));
  await screen.findByText(second.canonical_url);
  expect(JSON.parse(api.mock.calls[1][1].body)).toEqual({ title: "", url: second.canonical_url });
  if (!title) {
    expect(screen.queryByText("Save locally")).toBeNull();
    return;
  }
  fireEvent.click(screen.getByText("Save locally"));
  await screen.findByText(/Source saved/);
  expect(JSON.parse(api.mock.calls[2][1].body)).toMatchObject({ title, url: second.canonical_url });
});

const ready = { ...local, link: { edition_id: "e1", source_id: "n1234a", owned: true, desired: "active", revision: 8 },
  remote: { enabled: true, can_scan: true, interval_seconds: 3600, next_check_at: "2099-12-01T10:03:00Z" } };

it("does not retry a scan after a lost HTTP response and recovers through status", async () => {
  const api = vi.fn().mockResolvedValueOnce(response(sources)).mockResolvedValueOnce(response(ready))
    .mockRejectedValueOnce(new Error("offline")).mockResolvedValueOnce(response({
      ...ready, link: { ...ready.link, revision: 9 }, remote: { ...ready.remote, last_success_at: "2026-12-01T09:01:00Z" },
    }));
  vi.stubGlobal("fetch", api);
  openSources();
  fireEvent.click(await screen.findByText("Check now"));
  await screen.findByText(/Scan outcome unknown/);
  const check = screen.getByText("Check now") as HTMLButtonElement;
  expect(check.disabled).toBe(true);
  fireEvent.click(check);
  expect(api).toHaveBeenCalledTimes(3);
  expect(JSON.parse(api.mock.calls[2][1].body)).toEqual({ action: "scan", revision: 8 });
  fireEvent.click(screen.getByText("Refresh status"));
  await waitFor(() => expect(check.disabled).toBe(false));
  expect(api.mock.calls[3][1].method).toBe("GET");
  expect(screen.queryByText(/Scan outcome unknown/)).toBeNull();
  expect(screen.getByText(/Last success/).textContent).not.toContain("Unknown");
});

it("uses the manual retry window independently of the schedule and reports no fake partial catalog on rejection", async () => {
  const api = vi.fn().mockResolvedValueOnce(response(sources)).mockResolvedValueOnce(response(ready));
  vi.stubGlobal("fetch", api);
  openSources();
  const check = await screen.findByText("Check now") as HTMLButtonElement;
  expect(check.disabled).toBe(false);
  vi.useFakeTimers();
  try {
    api.mockResolvedValueOnce(response({ ...ready, issue: "watcher_rate_limited",
      scan: { outcome: "limited", partial: true, next_allowed_at: new Date(Date.now() + 60_000).toISOString() } }));
    await act(async () => { fireEvent.click(check); await vi.advanceTimersByTimeAsync(0); });
    expect(screen.getByText(/Next manual check/)).toBeTruthy();
    expect(screen.queryByText(/Partial catalog/)).toBeNull();
    expect(check.disabled).toBe(true);
    await act(async () => { await vi.advanceTimersByTimeAsync(60_001); });
    expect(check.disabled).toBe(false);
    expect(api).toHaveBeenCalledTimes(3);
  } finally { vi.useRealTimers(); }
});
