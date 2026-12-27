import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { MemoryRouter } from "react-router-dom";
import { QuickAddPage } from "../add/QuickAddPage";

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
