import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { InboxPicker } from "./InboxPicker";
import { contentRoute } from "./contentLinks";

const api = vi.hoisted(() => ({
  listInbox: vi.fn(), previewPickedEntry: vi.fn(), libraryEdition: vi.fn(), bindLibrarySource: vi.fn(),
  importPickedEntry: vi.fn(), librarySource: vi.fn(), getWork: vi.fn(), listWorks: vi.fn(),
}));
vi.mock("./contentApi", () => api);
vi.mock("../work/workApi", () => ({ getWork: api.getWork }));
vi.mock("../library/libraryApi", () => ({ listWorks: api.listWorks }));

const item = { label: "sample.txt", handle: "opaque", format: "txt" };
const edition = { work_id: "work", id: "ed", kind: "book", language: "ja", titles: [{ text: "Book", preferred: true }] };
const entry = { name: item.label, format: item.format, chapters: 1, language: "ja", title: "Sample" };
const source = (id: string) => ({ source: { title: "Book", edition_id: "ed", language: "ja",
  source_id: "row-" + id, source: { provider: "local", id } } });
const book = { id: "work", titles: edition.titles, editions: [edition] };
const target = { work: "work", edition: "ed" };
const button = (name: string | RegExp) => screen.findByRole("button", { name });
beforeEach(() => {
  vi.resetAllMocks();
  api.listInbox.mockResolvedValue({ entries: [item], truncated: false });
  api.previewPickedEntry.mockResolvedValue(entry);
  api.getWork.mockResolvedValue(book);
  api.libraryEdition.mockResolvedValue({ edition, sources: [source("one"), source("two")] });
});
afterEach(cleanup);

it("reports partial and empty lists, recovers a failed list, and ignores late inspection after refresh", async () => {
  api.listInbox.mockRejectedValueOnce(new Error("private")).mockResolvedValueOnce({ entries: [], truncated: true });
  let finish!: (preview: typeof entry) => void;
  api.previewPickedEntry.mockImplementationOnce(() => new Promise(resolve => { finish = resolve; }));
  render(<InboxPicker />);
  expect((await screen.findByRole("alert")).textContent).not.toMatch(/private/);
  fireEvent.click(await button("Refresh inbox"));
  await screen.findByText(/first 64/);
  await screen.findByText(/No available/);
  fireEvent.click(await button("Refresh inbox"));
  fireEvent.click(await button("Choose sample.txt"));
  fireEvent.click(await button("Refresh inbox"));
  await button("Choose sample.txt");
  await act(async () => finish(entry));
  expect(screen.queryByText("Choose an edition")).toBeNull();
  expect(api.previewPickedEntry).toHaveBeenCalledWith("opaque");
  expect(api.bindLibrarySource).not.toHaveBeenCalled();
});

it("requires an explicit copy and fresh approval when two sources have identical labels", async () => {
  render(<InboxPicker initial={target} />);
  fireEvent.click(await button("Choose sample.txt"));
  await button(/Use local copy .*one/);
  expect(screen.queryByText("Confirm import")).toBeNull();
  expect(screen.queryByText("Preview for this edition")).toBeNull();
  fireEvent.click(await button(/Use local copy .*one/));
  api.previewPickedEntry.mockResolvedValueOnce({ ...entry, edition_id: "ed", provider: "local", source_id: "one",
    preview_id: "a".repeat(64), base_revision: "", duplicates: [
      { title: "Sample", where: "library" },
      { title: "Sample", where: "staged", name: ".hidden.txt" },
      { title: "Sample", where: "staged", name: "skip\u202e.txt" },
      { title: "Sample", where: "staged" },
      { title: "Sample", where: "staged", name: "ok.txt" },
    ] });
  fireEvent.click(await button("Preview for this edition"));
  const override = await screen.findByLabelText("Override duplicate detection");
  expect(screen.getAllByText(/name withheld/)).toHaveLength(3);
  expect(screen.getByText("ok.txt")).toBeDefined();
  expect(document.body.textContent).not.toMatch(/\.hidden|\u202e/);
  fireEvent.click(override);
  expect((await button("Confirm import") as HTMLButtonElement).disabled).toBe(false);
  fireEvent.click(await button("Change local source"));
  fireEvent.click(await button(/Use local copy .*two/));
  expect(screen.queryByText("Confirm import")).toBeNull();
  api.previewPickedEntry.mockResolvedValueOnce({ ...entry, edition_id: "different", provider: "local", source_id: "two",
    preview_id: "b".repeat(64), base_revision: "" });
  fireEvent.click(await button("Preview for this edition"));
  expect((await screen.findByRole("alert")).textContent).toMatch(/does not match/);
  expect(api.previewPickedEntry).toHaveBeenLastCalledWith("opaque", { provider: "local", source_id: "two" });
  expect(api.importPickedEntry).not.toHaveBeenCalled();
  expect(api.bindLibrarySource).not.toHaveBeenCalled();
});

it("does not bind when the work or staged item changes before creation", async () => {
  api.listInbox.mockResolvedValueOnce({ entries: [item], truncated: false }).mockResolvedValue({ entries: [] });
  render(<InboxPicker initial={target} />);
  fireEvent.click(await button("Choose sample.txt"));
  fireEvent.click(await button("Create local source"));
  expect((await screen.findByRole("alert")).textContent).toMatch(/staged item changed/);
  api.getWork.mockResolvedValue({ ...book, id: "other" });
  fireEvent.click(await button("Create local source"));
  await screen.findByText(/Could not confirm/);
  expect(api.bindLibrarySource).not.toHaveBeenCalled();
  expect(api.librarySource).not.toHaveBeenCalled();
});

it("rejects ambiguous links, mismatched work ids, hidden path segments and incomplete source hints", async () => {
  for (const query of ["?work=w&edition=e", "?work=w&edition=e&provider=x&source=..", "?work=w&edition=e&inbox=1&source=x",
    "?inbox=1&inbox=1", "?inbox=1&work=w&edition=x%2Fy", "?source=a", "?work=w&work=z&inbox=1&edition=e"]) {
    expect(contentRoute(query)).toBeUndefined();
  }
  api.libraryEdition.mockResolvedValue({ edition: { ...edition, work_id: "wrong" }, sources: [] });
  render(<InboxPicker initial={target} />);
  fireEvent.click(await button("Choose sample.txt"));
  await button("Retry edition");
  expect(screen.queryByText("Create local source")).toBeNull();
});

it("never adopts an old search response after query change and retains the paging cursor on failure", async () => {
  let finish!: (data: unknown) => void;
  const result = (title: string) => ({ items: [{ work_id: "work", titles: [{ text: title }], matched_edition_ids: ["ed"],
    editions: [edition, { ...edition, id: "unrelated" }] }], total: 1, next_cursor: "opaque+cursor" });
  api.listWorks.mockImplementationOnce(() => new Promise(resolve => { finish = resolve; }))
    .mockResolvedValueOnce(result("Second")).mockRejectedValueOnce(new Error("late"))
    .mockResolvedValueOnce({ ...result("Third"), next_cursor: null });
  render(<InboxPicker />);
  fireEvent.click(await button("Choose sample.txt"));
  fireEvent.click(await button("Search books"));
  fireEvent.change(screen.getByLabelText("Search book titles"), { target: { value: "new" } });
  fireEvent.click(await button("Search books"));
  await button(/Choose Second/);
  await act(async () => finish(result("First")));
  expect(screen.queryByText("First")).toBeNull();
  expect(screen.queryByText(/unrelated/)).toBeNull();
  fireEvent.click(await button("Next results"));
  await screen.findByRole("alert");
  fireEvent.click(await button("Next results"));
  await button(/Choose Third/);
  expect(api.listWorks).toHaveBeenLastCalledWith(expect.objectContaining({ cursor: "opaque+cursor", query: "new", limit: 10 }));
  expect(api.getWork).not.toHaveBeenCalled();
});

it("requires an explicit language for a file and edition without language metadata", async () => {
  api.previewPickedEntry.mockResolvedValue({ ...entry, language: "" });
  api.libraryEdition.mockResolvedValue({ edition: { ...edition, language: null }, sources: [] });
  render(<InboxPicker initial={target} />);
  fireEvent.click(await button("Choose sample.txt"));
  const language = await screen.findByLabelText("Local source language") as HTMLInputElement;
  expect(language.value).toBe("");
  expect((await button("Create local source") as HTMLButtonElement).disabled).toBe(true);
  fireEvent.change(language, { target: { value: "uk" } });
  expect((await button("Create local source") as HTMLButtonElement).disabled).toBe(false);
  expect(api.bindLibrarySource).not.toHaveBeenCalled();
});
