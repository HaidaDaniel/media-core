// Content library screen: the unconfigured state, the configured source
// lookup and the explicit mutation actions. The API module is mocked; the
// browser never sees a bearer key.
//
// Task 0100 regression coverage: fixtures mirror the real Go wire shapes
// (nested source identity, internal source_id, omitted optional fields) and
// each fix carries a test that fails against the pre-fix screen — most
// importantly the published/downloaded counts, which the fixture keeps at
// deliberately different values so any conflated counter shows up.
import { act, cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError } from "../api/client";
import { ContentPage } from "./ContentPage";
import type { EditionContentWire, LibraryStatusWire, SourceViewWire } from "./contentApi";

const mocks = vi.hoisted(() => ({
  list: vi.fn(),
  status: vi.fn(),
  download: vi.fn(),
  submit: vi.fn(),
  source: vi.fn(),
  bind: vi.fn(),
  importInbox: vi.fn(),
  previewInbox: vi.fn(),
  importTranslation: vi.fn(),
  createJob: vi.fn(),
  setPolicy: vi.fn(),
  createTranslation: vi.fn(),
  edition: vi.fn(),
}));

vi.mock("../library/libraryApi", () => ({ listWorks: mocks.list }));
vi.mock("./downloadApi", () => ({ downloadPlan: mocks.download, requestDownloads: mocks.submit }));
vi.mock("./contentApi", () => ({
  libraryStatus: () => mocks.status(),
  librarySource: (...args: unknown[]) => mocks.source(...args),
  bindLibrarySource: (...args: unknown[]) => mocks.bind(...args),
  importInbox: (...args: unknown[]) => mocks.importInbox(...args),
  previewInboxImport: (...args: unknown[]) => mocks.previewInbox(...args),
  importExternalTranslation: (...args: unknown[]) => mocks.importTranslation(...args),
  createDownloadJob: (...args: unknown[]) => mocks.createJob(...args),
  setPolicy: (...args: unknown[]) => mocks.setPolicy(...args),
  createTranslation: (...args: unknown[]) => mocks.createTranslation(...args),
  libraryEdition: (...args: unknown[]) => mocks.edition(...args),
}));

const unconfigured: LibraryStatusWire = { configured: false, library_root_configured: false };
const configured: LibraryStatusWire = { configured: true, library_root_configured: true };

// sourceView mirrors the Go library.Source wire: source_id is the internal
// row id, source carries the external identity. The published revision holds
// 5 chapters while the current inventory holds 3: the two counters must
// never be conflated.
function sourceView(): SourceViewWire {
  return {
    source: {
      source_id: "s1", source: { provider: "narou", id: "n2166fe" },
      edition_id: "e1", language: "ja", title: "作品",
      current_revision: "rev1",
      created_at: "2026-12-02T00:00:00Z", updated_at: "2026-12-02T00:00:00Z",
    },
    current_inventory: {
      version: 1, source: { provider: "narou", id: "n2166fe" }, language: "ja", title: "作品",
      chapters: [
        { number: 1, filename: "0001.txt", source_sha256: "abc" },
        { number: 2, filename: "0002.txt", source_sha256: "abd" },
        { number: 3, filename: "0003.txt", source_sha256: "abe" },
      ],
      inventory_sha256: "abc",
    },
    revisions: [{ revision_id: "rev1", inventory_sha256: "abc", chapter_count: 5, published_at: "2026-12-02T00:00:00Z" }],
  };
}

// sourceViewNoRevision is a bound source without any published revision.
function sourceViewNoRevision(): SourceViewWire {
  const base = sourceView();
  delete base.source.current_revision;
  base.current_inventory = null;
  base.revisions = [];
  return base;
}

function editionContent(): EditionContentWire {
  return {
    edition: {
      id: "e1", work_id: "w1", kind: "web_novel",
      titles: [{ id: "t1", text: "作品", language: "ja", kind: "original", preferred: true }],
      progress: { chapter: { id: "p1", unit: "chapter", position: "3", total: "12" } },
    },
    sources: [sourceView()],
    translations: [
      {
        id: "tv1", edition_id: "e1", language: "en", source_id: "s1", source_revision: "rev1",
        origin: "machine", status: "draft", created_at: "2026-12-02T00:00:00Z", updated_at: "2026-12-02T00:00:00Z",
      },
      {
        id: "tv2", edition_id: "e1", language: "ru", source_id: "s1", source_revision: "rev1",
        origin: "imported", status: "draft", created_at: "2026-12-03T00:00:00Z", updated_at: "2026-12-03T00:00:00Z",
      },
    ],
    translation_progress: { total: 12, translated: 5, missing: 7, stale: 2, approved: 1 },
  };
}

afterEach(() => {
  cleanup();
  vi.resetAllMocks();
  vi.useRealTimers();
  vi.restoreAllMocks();
});

function catalog(view: SourceViewWire, state = "ready") {
  const source = view.source.source.id;
  return {
    edition_id: view.source.edition_id, source_id: source, state, revision: view.source.current_revision,
    plan_id: state === "ready" ? "snapshot" : undefined, generation: "g1",
    policy: { provider: "narou", source_id: source, mode: "manual", enabled: true },
    available: 3, local: 0, missing: 3, active: 0, removed: 1, changed: 0, page: 1, pages: 1, runs: [], jobs: [],
    chapters: [1, 3, 42, 9].map(number => ({ number, local: false, changed: false, removed: number === 9, active: false })),
  };
}

async function renderWithSource(view: SourceViewWire, plan: unknown = catalog(view, "unlinked")): Promise<void> {
  mocks.download.mockResolvedValue(plan);
  mocks.status.mockResolvedValue(configured);
  mocks.source.mockResolvedValue(view);
  mocks.edition.mockResolvedValue(editionContent());
  render(<ContentPage />);
  fireEvent.click(await screen.findByText("Advanced tools and connections"));
  fireEvent.change(await screen.findByLabelText("Source id"), { target: { value: "n2166fe" } });
  fireEvent.click(screen.getByRole("button", { name: "Find source" }));
  expect(await screen.findByText("作品")).toBeDefined();
}

describe("ContentPage", () => {
  it("rejects a replaced source and ignores a pending check after changing books", async () => {
    mocks.status.mockResolvedValue(configured);
    mocks.list.mockResolvedValue({ items: [{ work_id: "w1", titles: [{ text: "Wind" }], matched_edition_ids: ["e1"],
      editions: [editionContent().edition] }], total: 1 });
    let finish!: (data: EditionContentWire) => void;
    const other = sourceView();
    other.source.source_id = "unrelated";
    mocks.edition.mockResolvedValueOnce(editionContent())
      .mockResolvedValueOnce({ ...editionContent(), sources: [other] })
      .mockImplementationOnce(() => new Promise(resolve => { finish = resolve; }));
    render(<ContentPage />);
    const click = async (name: RegExp) => fireEvent.click(await screen.findByRole("button", { name }));
    await click(/Search books/);
    await click(/Choose Wind/);
    await click(/Open 作品/);
    expect((await screen.findByRole("alert")).textContent).toContain("unavailable or changed");
    expect(screen.queryByLabelText("Translated text")).toBeNull();
    await click(/Open 作品/);
    await click(/Change book/);
    await act(async () => finish(editionContent()));
    expect(screen.queryByLabelText("Translated text")).toBeNull();
    expect(screen.getByLabelText("Search book titles")).toBeDefined();
    expect(mocks.download).not.toHaveBeenCalled();
    expect(mocks.importTranslation).not.toHaveBeenCalled();
  });

  it("reports local Watcher configuration without claiming remote health", async () => {
    mocks.status.mockResolvedValue({
      ...configured, watcher_configured: true, watcher_sync_configured: false, narou_downloader_configured: false,
    });
    render(<ContentPage />);
    fireEvent.click(await screen.findByText("Advanced tools and connections"));
    const panel = within(await screen.findByRole("article", { name: "Release Watcher settings" }));
    expect(panel.getByText("Configured")).not.toBeNull();
    expect(panel.getAllByText("Not configured")).toHaveLength(2);
    expect(panel.getByText(/separate download worker/)).not.toBeNull();
    expect(panel.getByText("Sources and monitoring")).not.toBeNull();
    expect(panel.queryByText(/connected|healthy/i)).toBeNull();
  });

  it("degrades cleanly when the library is unconfigured", async () => {
    mocks.status.mockResolvedValue(unconfigured);
    render(<ContentPage />);
    expect(await screen.findByText("Content library not configured")).toBeDefined();
    expect(screen.queryByText("Manual import")).toBeNull();
  });

  it("shows a configured source with its external identity and distinct published/downloaded counts", async () => {
    await renderWithSource(sourceView());
    // The identity line reads the nested Go source identity, never undefined.
    expect(screen.getByText(/narou\/n2166fe · ja/)).toBeDefined();
    expect(screen.getByText(/0001\.txt/)).toBeDefined();
    // Published (current revision manifest) and downloaded (current
    // inventory) are distinct fields with distinct values in the fixture.
    expect(screen.getByText(/Published: 5 chapter\(s\) \(current revision\)/)).toBeDefined();
    expect(screen.getByText(/Downloaded: 3 chapter\(s\) \(current inventory\)/)).toBeDefined();
  });

  it("invalidates a pending ID lookup when the user edits the field before resubmitting", async () => {
    mocks.status.mockResolvedValue(configured);
    let finish!: (data: SourceViewWire) => void;
    mocks.source.mockImplementationOnce(() => new Promise(resolve => { finish = resolve; }));
    render(<ContentPage />);
    fireEvent.click(await screen.findByText("Advanced tools and connections"));
    const input = screen.getByLabelText("Source id");
    fireEvent.change(input, { target: { value: "n2166fe" } });
    fireEvent.click(screen.getByRole("button", { name: "Find source" }));
    fireEvent.change(input, { target: { value: "n1234a" } });
    await act(async () => finish(sourceView()));
    expect(screen.queryByLabelText("Translated text")).toBeNull();
    expect(mocks.edition).not.toHaveBeenCalled();
    expect(mocks.download).not.toHaveBeenCalled();
  });

  it("never invents data when the lookup fails", async () => {
    mocks.status.mockResolvedValue(configured);
    mocks.source.mockRejectedValue(new Error("not found"));
    render(<ContentPage />);
    fireEvent.click(await screen.findByText("Advanced tools and connections"));
    expect(await screen.findByText("Find source")).toBeDefined();
    fireEvent.change(screen.getByLabelText("Source id"), { target: { value: "nope" } });
    fireEvent.click(screen.getByRole("button", { name: "Find source" }));
    expect(await screen.findByRole("alert")).toBeDefined();
    expect(screen.queryByText("作品")).toBeNull();
  });

  it("invalidates preview and override on a changed name, producer or edition context", async () => {
    mocks.status.mockResolvedValue(configured);
    mocks.previewInbox.mockResolvedValue({
      name: "a.txt", format: "txt", chapters: 1, title: "First", language: "ja",
      provider: "narou", source_id: "n2166fe", edition_id: "e1", base_revision: "", preview_id: "a".repeat(64),
      duplicates: [{ where: "library", title: "First" }],
    });
    render(<ContentPage />);
    fireEvent.click(await screen.findByText("Advanced tools and connections"));
    const source = await screen.findByLabelText("Source id");
    fireEvent.change(source, { target: { value: "n2166fe" } });
    const inbox = screen.getByLabelText("Inbox entry name");
    const preview = () => screen.getByRole("button", { name: "Preview entry" });
    const confirm = () => screen.queryByRole("button", { name: "Confirm import" });
    fireEvent.change(inbox, { target: { value: "a.txt" } });
    fireEvent.click(preview());
    fireEvent.click(await screen.findByLabelText("Override duplicate detection"));
    fireEvent.change(inbox, { target: { value: "b.txt" } });
    expect(confirm()).toBeNull();
    fireEvent.change(inbox, { target: { value: "a.txt" } });
    fireEvent.click(preview());
    expect((await screen.findByLabelText("Override duplicate detection") as HTMLInputElement).checked).toBe(false);
    fireEvent.change(source, { target: { value: "another" } });
    expect(confirm()).toBeNull();
    fireEvent.change(source, { target: { value: "n2166fe" } });
    fireEvent.click(preview());
    await screen.findByLabelText("Override duplicate detection");
    fireEvent.change(screen.getByLabelText("Provider"), { target: { value: "other" } });
    expect(confirm()).toBeNull();
    expect(mocks.importInbox).not.toHaveBeenCalled();
  });

  it("inspects without publishing, requires a bound preview and carries only its duplicate decision", async () => {
    mocks.status.mockResolvedValue(configured);
    const entry = { name: "book.epub", format: "epub", chapters: 3, title: "Издание", creator: "Автор",
      language: "ru", duplicates: [{ where: "library", work_id: "w1", title: "Издание" }] };
    const target = { provider: "narou", source_id: "n2166fe", edition_id: "e1",
      base_revision: "b".repeat(64), preview_id: "a".repeat(64) };
    mocks.previewInbox.mockResolvedValueOnce(entry).mockResolvedValueOnce({ ...entry, ...target });
    mocks.importInbox.mockResolvedValue({ name: "book.epub", status: "imported", chapters: 3, revision_id: "rev9" });
    render(<ContentPage />);
    fireEvent.click(await screen.findByText("Advanced tools and connections"));
    fireEvent.change(await screen.findByLabelText("Inbox entry name"), { target: { value: "book.epub" } });
    fireEvent.click(screen.getByRole("button", { name: "Preview entry" }));
    expect(await screen.findByText(/3 chapter/)).toBeDefined();
    expect(screen.getByText(/Duplicate title candidates/)).toBeDefined();
    expect(screen.queryByRole("button", { name: "Confirm import" })).toBeNull();
    fireEvent.change(screen.getByLabelText("Source id"), { target: { value: "n2166fe" } });
    expect(screen.queryByText(/3 chapter/)).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Preview entry" }));
    const confirm = await screen.findByRole("button", { name: "Confirm import" });
    fireEvent.click(confirm);
    expect(mocks.importInbox).not.toHaveBeenCalled();
    fireEvent.click(screen.getByLabelText("Override duplicate detection"));
    fireEvent.click(confirm);
    expect(await screen.findByText(/Imported revision rev9/)).toBeDefined();
    expect(mocks.importInbox).toHaveBeenCalledWith({
      ...target, name: "book.epub", language: "ru", title: "Издание", override_duplicates: true, dry_run: false,
    });
  });

  it("ignores late previews and clears an outdated confirmation on failure", async () => {
    mocks.status.mockResolvedValue(configured);
    const target = { format: "epub", chapters: 2, title: "Издание", provider: "narou", source_id: "n2166fe",
      edition_id: "e1", language: "ru", preview_id: "c".repeat(64), base_revision: "" };
    let finish!: (data: unknown) => void;
    mocks.previewInbox.mockImplementationOnce(() => new Promise(resolve => { finish = resolve; }))
      .mockResolvedValueOnce({ ...target, name: "latest.epub" });
    mocks.importInbox.mockRejectedValue(new ApiError("revision_conflict", 409, "The stored revision changed.", false));
    render(<ContentPage />);
    fireEvent.click(await screen.findByText("Advanced tools and connections"));
    fireEvent.change(await screen.findByLabelText("Source id"), { target: { value: "n2166fe" } });
    const name = screen.getByLabelText("Inbox entry name");
    fireEvent.change(name, { target: { value: "old.epub" } });
    fireEvent.click(screen.getByRole("button", { name: "Preview entry" }));
    fireEvent.change(name, { target: { value: "latest.epub" } });
    fireEvent.click(screen.getByRole("button", { name: "Preview entry" }));
    const confirm = await screen.findByRole("button", { name: "Confirm import" });
    await act(async () => finish({ ...target, name: "old.epub", title: "Earlier" }));
    expect(screen.queryByText(/Earlier/)).toBeNull();
    fireEvent.click(confirm);
    expect((await screen.findByRole("alert")).textContent).toMatch(/stored revision changed.*preview again/);
    expect(mocks.importInbox).toHaveBeenCalledWith(expect.objectContaining({ name: "latest.epub", override_duplicates: false }));
    expect(screen.queryByRole("button", { name: "Confirm import" })).toBeNull();
  });

  it("imports an external translation bound to the looked-up source's confirmed revision", async () => {
    await renderWithSource(sourceView());
    mocks.importTranslation.mockResolvedValue({
      id: "tv2", edition_id: "e1", language: "ru", source_id: "s1", source_revision: "rev1",
      origin: "imported", status: "draft", created_at: "2026-12-03T00:00:00Z", updated_at: "2026-12-03T00:00:00Z",
    });
    fireEvent.change(screen.getByLabelText("Translated text"), { target: { value: "первая глава" } });
    fireEvent.click(screen.getByRole("button", { name: "Import external translation" }));
    expect(await screen.findByText("External translation imported")).toBeDefined();
    // The external identity addresses the import; the edition comes from the
    // looked-up source, never from a free-text field that could mismatch.
    expect(mocks.importTranslation).toHaveBeenCalledWith(expect.objectContaining({
      edition_id: "e1", provider: "narou", source_id: "n2166fe", source_revision: "rev1",
      language: "ru", chapters: [{ number: 1, text: "первая глава" }],
    }));
  });

  it("retains a rejected correction and clears the previous success", async () => {
    await renderWithSource(sourceView());
    const input = screen.getByLabelText("Translated text");
    expect(screen.getByText(/imports chapter 1 only/)).toBeDefined();
    const submit = () => fireEvent.click(screen.getByRole("button", { name: "Import external translation" }));
    mocks.importTranslation.mockResolvedValueOnce({});
    fireEvent.change(input, { target: { value: "первый вариант" } });
    submit();
    await screen.findByText("External translation imported");
    fireEvent.change(input, { target: { value: "исправление" } });
    expect(screen.queryByText("External translation imported")).toBeNull();
    mocks.importTranslation.mockRejectedValueOnce(new ApiError("conflict", 409, "No changes were saved", false));
    submit();
    expect(await screen.findByText("No changes were saved")).toBeDefined();
    expect(screen.getByDisplayValue("исправление")).toBeDefined();
    expect(screen.queryByText("External translation imported")).toBeNull();
  });

  it("creates a machine draft against the internal source id and the entered language", async () => {
    await renderWithSource(sourceView());
    mocks.createTranslation.mockResolvedValue({
      id: "tv1", edition_id: "e1", language: "ru", source_id: "s1", source_revision: "rev1",
      origin: "machine", status: "draft", created_at: "2026-12-04T00:00:00Z", updated_at: "2026-12-04T00:00:00Z",
    });
    fireEvent.change(screen.getByLabelText("Translation language"), { target: { value: "ru" } });
    fireEvent.click(screen.getByRole("button", { name: "Create translation draft" }));
    expect(await screen.findByText("Translation draft created")).toBeDefined();
    expect(mocks.createTranslation).toHaveBeenCalledWith(expect.objectContaining({
      edition_id: "e1", language: "ru", source_id: "s1", source_revision: "rev1",
    }));
  });

  it("guards drafts and external imports until a source revision exists", async () => {
    await renderWithSource(sourceViewNoRevision());
    expect(screen.getByText(/A published source revision is required/)).toBeDefined();
    fireEvent.change(screen.getByLabelText("Translated text"), { target: { value: "первая глава" } });
    fireEvent.click(screen.getByRole("button", { name: "Create translation draft" }));
    fireEvent.click(screen.getByRole("button", { name: "Import external translation" }));
    expect(mocks.createTranslation).not.toHaveBeenCalled();
    expect(mocks.importTranslation).not.toHaveBeenCalled();
  });

  it("sends acquisition policy and download jobs with the external source identity", async () => {
    await renderWithSource(sourceView());
    mocks.setPolicy.mockResolvedValue({ provider: "narou", source_id: "n2166fe", mode: "automatic", enabled: true });
    mocks.createJob.mockResolvedValue({
      id: "job1", provider: "narou", source_id: "n2166fe", status: "queued",
      missing_chapters: [], refresh_chapters: [], remove_chapters: [],
      attempts: 0, max_attempts: 3, created_at: "2026-12-04T00:00:00Z", updated_at: "2026-12-04T00:00:00Z",
    });
    fireEvent.click(await screen.findByRole("button", { name: "Enable automatic downloads" }));
    expect(await screen.findByText("Automatic download policy enabled")).toBeDefined();
    expect(mocks.setPolicy).toHaveBeenCalledWith({
      provider: "narou", source_id: "n2166fe", mode: "automatic", enabled: true,
    }, expect.any(AbortSignal));
    await waitFor(() => expect((screen.getByRole("button", { name: "Request download update" }) as HTMLButtonElement).disabled).toBe(false));
    fireEvent.click(screen.getByRole("button", { name: "Request download update" }));
    expect(mocks.createJob).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "Confirm update" }));
    expect(await screen.findByText(/Download job job1 created \(queued\)/)).toBeDefined();
    // The job names real chapters from the current inventory; the UI never
    // posts an empty chapter list the server would reject.
    expect(mocks.createJob).toHaveBeenCalledWith(expect.objectContaining({
      provider: "narou", source_id: "n2166fe",
      missing_chapters: [], refresh_chapters: [1, 2, 3], remove_chapters: [],
      trigger: "manual", max_attempts: 3,
    }));
  });

  it("offers first downloads from a confirmed catalog even without local files", async () => {
    const view = sourceViewNoRevision();
    await renderWithSource(view, catalog(view));
    fireEvent.click(await screen.findByRole("button", { name: "Download missing" }));
    expect(screen.getByText("Chapters · 1, 3, 42")).toBeDefined();
    expect(mocks.submit).not.toHaveBeenCalled();
    mocks.submit.mockResolvedValue({ queued: 3, active: 0, present: 0, unavailable: 1, jobs: ["job"] });
    const button = screen.getByRole("button", { name: "Confirm download" });
    fireEvent.click(button);
    fireEvent.click(button);
    expect(await screen.findByText(/Queued 3 chapter/)).toBeDefined();
    expect(mocks.submit).toHaveBeenCalledTimes(1);
    expect(mocks.submit).toHaveBeenCalledWith("e1", "n2166fe", {
      action: "missing", confirm: true, intent_id: expect.any(String), plan_id: "snapshot",
    }, expect.any(AbortSignal));
  });

  it("keeps the download update disabled without a readable inventory", async () => {
    await renderWithSource(sourceViewNoRevision());
    expect((await screen.findByRole("button", { name: "Request download update" }) as HTMLButtonElement).disabled).toBe(true);
    fireEvent.click(screen.getByRole("button", { name: "Request download update" }));
    expect(mocks.createJob).not.toHaveBeenCalled();
  });

  it("shows distinct translated and read counts plus real translation rows for the edition", async () => {
    await renderWithSource(sourceView());
    // The edition content loads automatically for the looked-up source.
    expect(mocks.edition).toHaveBeenCalledWith("e1");
    expect(await screen.findByText(/Translated: 5 of 12 chapter/)).toBeDefined();
    expect(screen.getByText(/Read \(chapter unit\): 3 of 12/)).toBeDefined();
    // Per-source published/downloaded stay distinct from the translated count.
    expect(screen.getByText(/narou\/n2166fe: published 5 · downloaded 3 · 1 revision\(s\)/)).toBeDefined();
    // Only real translation_versions rows are listed, with their origin.
    expect(screen.getByText(/origin machine/)).toBeDefined();
    expect(screen.getByText(/origin imported/)).toBeDefined();
    // A manual load replaces the edition context.
    mocks.edition.mockResolvedValue({ ...editionContent(), edition: { ...editionContent().edition, id: "e2" } });
    fireEvent.change(screen.getByLabelText("Edition id"), { target: { value: "e2" } });
    fireEvent.click(screen.getByRole("button", { name: "Load edition" }));
    expect(await screen.findByText(/origin machine/)).toBeDefined();
    expect(mocks.edition).toHaveBeenCalledWith("e2");
  });

  it("binds a source to the edition entered in the bind card", async () => {
    mocks.status.mockResolvedValue(configured);
    mocks.bind.mockResolvedValue(sourceView().source);
    render(<ContentPage />);
    fireEvent.click(await screen.findByText("Advanced tools and connections"));
    fireEvent.change(await screen.findByLabelText("Source id"), { target: { value: "n2166fe" } });
    fireEvent.change(screen.getByLabelText("Edition id to bind"), { target: { value: "e9" } });
    fireEvent.click(screen.getByRole("button", { name: "Bind source to edition" }));
    expect(mocks.bind).not.toHaveBeenCalled();
    fireEvent.change(screen.getByLabelText("Source language"), { target: { value: "uk" } });
    fireEvent.click(screen.getByRole("button", { name: "Bind source to edition" }));
    expect(await screen.findByText("Source bound")).toBeDefined();
    expect(mocks.bind).toHaveBeenCalledWith(expect.objectContaining({
      provider: "narou", source_id: "n2166fe", edition_id: "e9", language: "uk",
    }));
    // Without an edition id nothing is posted.
    vi.clearAllMocks();
    fireEvent.change(screen.getByLabelText("Edition id to bind"), { target: { value: "" } });
    fireEvent.click(screen.getByRole("button", { name: "Bind source to edition" }));
    expect(mocks.bind).not.toHaveBeenCalled();
  });
});

describe("Confirmed download plans", () => {
  const click = async (name: string) => {
    const button = await screen.findByRole("button", { name });
    await waitFor(() => expect((button as HTMLButtonElement).disabled).toBe(false));
    fireEvent.click(button);
  };
  const receipt = { queued: 1, active: 0, present: 0, unavailable: 0, jobs: ["job"] };

  it("replays exactly the confirmed selection on a lost reply and refuses a removed number", async () => {
    const view = sourceViewNoRevision();
    await renderWithSource(view, catalog(view));
    fireEvent.click(await screen.findByText(/Choose chapters/));
    fireEvent.click(screen.getByLabelText("Chapter 3 · Missing"));
    expect((screen.getByLabelText("Chapter 9 · Unavailable") as HTMLInputElement).disabled).toBe(true);
    await click("Download selected");
    mocks.submit.mockRejectedValueOnce(new ApiError("internal_error", 0, "/private/worker", true))
      .mockResolvedValue(receipt);
    await click("Confirm download");
    expect(await screen.findByText(/No receipt received/)).toBeDefined();
    expect(screen.queryByText(/private/)).toBeNull();
    await click("Retry same request");
    expect(await screen.findByText(/Queued 1 chapter/)).toBeDefined();
    expect(mocks.submit.mock.calls[0][2]).toMatchObject({ chapters: [3], action: "selected" });
    expect(mocks.submit.mock.calls[1][2]).toEqual(mocks.submit.mock.calls[0][2]);
  });

  it("withholds old offers when offline or paused and retires a stale confirmation", async () => {
    const view = sourceView();
    await renderWithSource(view, catalog(view));
    await click("Download all updates");
    mocks.download.mockRejectedValueOnce(new Error("/private/storage"));
    mocks.submit.mockRejectedValue(new ApiError("revision_conflict", 409, "/private/storage", false));
    await click("Confirm download");
    expect(await screen.findByText(/catalog or queue changed/)).toBeDefined();
    expect(await screen.findByText(/Download status unavailable/)).toBeDefined();
    expect(screen.queryByText(/private/)).toBeNull();
    expect(screen.queryByText("Download all updates")).toBeNull();
    expect(screen.queryByText("Request download update")).toBeNull();
    mocks.download.mockResolvedValue(catalog(view, "paused"));
    await click("Refresh status");
    expect(await screen.findByText(/Downloads on hold/)).toBeDefined();
    expect(screen.queryByText("Download missing")).toBeNull();
    expect(mocks.submit).toHaveBeenCalledTimes(1);
  });

  it("uses the failed job identity and resets history cursors on success", async () => {
    const view = sourceViewNoRevision();
    const plan = { ...catalog(view), next_jobs: "job-10", next_runs: "run-10" };
    await renderWithSource(view, plan);
    mocks.download.mockResolvedValue({ ...plan, jobs: [{ id: "job-11", count: 2, status: "failed",
      reason: "failed", attempts: 3, max_attempts: 3, failure_id: "failure", error: "/private/argv" }] });
    await click("Older jobs");
    expect(await screen.findByText(/Download failed/)).toBeDefined();
    expect(screen.queryByText(/private/)).toBeNull();
    expect(mocks.download.mock.calls.at(-1)?.[2]).toEqual({ page: 1, jobs_before: "job-10" });
    fireEvent.click(screen.getByText("Worker attempts"));
    await click("Older attempts");
    await click("Retry job job-11");
    expect(mocks.download.mock.calls.at(-1)?.[2]).toEqual({ page: 1, jobs_before: "job-10", runs_before: "run-10" });
    mocks.submit.mockResolvedValue({ ...receipt, jobs: ["job-12"] });
    mocks.download.mockResolvedValue({ ...plan, jobs: [{ id: "job-12", count: 1, status: "queued",
      attempts: 0, max_attempts: 3, created_at: "2026-01-02T12:00:00Z" }] });
    await click("Confirm download");
    expect(await screen.findByText(/Queued 1 chapter/)).toBeDefined();
    expect(mocks.submit.mock.calls[0][2]).toMatchObject({ action: "retry", job_id: "job-11", failure_id: "failure" });
    // The receipt can render before the history request starts.
    expect(await screen.findByText(/Job job-12 ·/)).toBeDefined();
    expect(mocks.download.mock.calls.at(-1)?.[2]).toEqual({ page: 1 });
  });

  it("ignores a slow previous lookup and reloads a newly published revision", async () => {
    const view = sourceViewNoRevision();
    let finish!: (view: SourceViewWire) => void;
    mocks.status.mockResolvedValue(configured);
    mocks.source.mockImplementationOnce(() => new Promise(resolve => { finish = resolve; })).mockResolvedValueOnce(view)
      .mockResolvedValue(sourceView());
    mocks.edition.mockResolvedValue(editionContent());
    mocks.download.mockResolvedValue(catalog(sourceView()));
    render(<ContentPage />);
    fireEvent.click(await screen.findByText("Advanced tools and connections"));
    const input = await screen.findByLabelText("Source id");
    fireEvent.change(input, { target: { value: "n1111a" } });
    await click("Find source");
    fireEvent.change(input, { target: { value: "n2166fe" } });
    await click("Find source");
    expect(await screen.findByText(/Revision: rev1/)).toBeDefined();
    await act(async () => finish({ ...view, source: { ...view.source, title: "Old source" } }));
    expect(screen.queryByText("Old source")).toBeNull();
    expect(mocks.source.mock.calls.at(-1)).toEqual(["narou", "n2166fe"]);
    expect(mocks.download).toHaveBeenCalledTimes(1);
  });

  it("polls a bounded number of times and cancels hidden or unmounted reads", async () => {
    const view = sourceViewNoRevision();
    const plan = { ...catalog(view), active: 1 };
    await renderWithSource(view, plan);
    expect(await screen.findByText("Checking for progress…")).toBeDefined();
    const visible = vi.spyOn(document, "visibilityState", "get");
    visible.mockReturnValue("hidden");
    await act(async () => document.dispatchEvent(new Event("visibilitychange")));
    expect(mocks.download.mock.calls[0][3].aborted).toBe(true);
    vi.useFakeTimers();
    await act(async () => { await vi.advanceTimersByTimeAsync(120_000); });
    expect(mocks.download).toHaveBeenCalledTimes(1);
    visible.mockReturnValue("visible");
    await act(async () => document.dispatchEvent(new Event("visibilitychange")));
    await act(async () => { await vi.advanceTimersByTimeAsync(300_000); });
    expect(mocks.download).toHaveBeenCalledTimes(6);
    cleanup();
    expect(mocks.download.mock.calls.at(-1)?.[3].aborted).toBe(true);
  });
});

describe("Reading across download changes", () => {
  it("does not overwrite a pause saved by another device", async () => {
    const view = sourceViewNoRevision();
    const plan = catalog(view);
    await renderWithSource(view, plan);
    mocks.download.mockResolvedValue({ ...plan, state: "paused", policy: { ...plan.policy, enabled: false } });
    fireEvent.click(await screen.findByRole("button", { name: "Enable automatic downloads" }));
    expect(await screen.findByText(/policy or source changed/)).toBeDefined();
    expect(await screen.findByRole("button", { name: "Resume downloads" })).toBeDefined();
    expect(mocks.setPolicy).not.toHaveBeenCalled();
  });

  it("keeps numbers across pages of one plan and drops the selection on a different plan", async () => {
    const view = sourceViewNoRevision();
    const first = { ...catalog(view), pages: 2 };
    await renderWithSource(view, first);
    fireEvent.click(await screen.findByText(/Choose chapters/));
    fireEvent.click(screen.getByLabelText("Chapter 42 · Missing"));
    const second = { ...first, page: 2, chapters: [{ ...first.chapters[0], number: 123 }] };
    mocks.download.mockResolvedValue(second);
    fireEvent.click(screen.getByRole("button", { name: "Next chapters" }));
    fireEvent.click(await screen.findByLabelText("Chapter 123 · Missing"));
    fireEvent.click(screen.getByRole("button", { name: "Download selected" }));
    expect(screen.getByText("Chapters 42, 123")).toBeDefined();
    mocks.download.mockResolvedValue({ ...second, plan_id: "different", chapters: [] });
    fireEvent.click(screen.getByRole("button", { name: "Cancel" }));
    await waitFor(() => expect(screen.queryByLabelText("Chapter 123 · Missing")).toBeNull());
    expect(screen.queryByText("Download selected")).toBeNull();
    expect(mocks.submit).not.toHaveBeenCalled();
  });

  it("does not silently bind entered text to an original changed by a download", async () => {
    const view = sourceView();
    await renderWithSource(view, catalog(view));
    fireEvent.change(await screen.findByLabelText("Translated text"), { target: { value: "Retain this" } });
    mocks.download.mockResolvedValue({ ...catalog(view), revision: "rev2" });
    mocks.source.mockResolvedValue({ ...view, source: { ...view.source, current_revision: "rev2" } });
    fireEvent.click(await screen.findByRole("button", { name: "Refresh status" }));
    expect(await screen.findByText(/The original changed/)).toBeDefined();
    expect(screen.getByDisplayValue("Retain this")).toBeDefined();
    fireEvent.click(screen.getByRole("button", { name: "Import external translation" }));
    expect(mocks.importTranslation).not.toHaveBeenCalled();
  });
});
