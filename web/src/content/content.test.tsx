// Content library screen: the unconfigured state, the configured source
// lookup and the explicit mutation actions. The API module is mocked; the
// browser never sees a bearer key.
//
// Task 0100 regression coverage: fixtures mirror the real Go wire shapes
// (nested source identity, internal source_id, omitted optional fields) and
// each fix carries a test that fails against the pre-fix screen — most
// importantly the published/downloaded counts, which the fixture keeps at
// deliberately different values so any conflated counter shows up.
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ApiError } from "../api/client";
import { ContentPage } from "./ContentPage";
import type { EditionContentWire, LibraryStatusWire, SourceViewWire } from "./contentApi";

const mocks = vi.hoisted(() => ({
  status: vi.fn(),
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
  vi.clearAllMocks();
});

async function renderWithSource(view: SourceViewWire): Promise<void> {
  mocks.status.mockResolvedValue(configured);
  mocks.source.mockResolvedValue(view);
  mocks.edition.mockResolvedValue(editionContent());
  render(<ContentPage />);
  fireEvent.change(await screen.findByLabelText("Source id"), { target: { value: "n2166fe" } });
  fireEvent.click(screen.getByRole("button", { name: "Find source" }));
  expect(await screen.findByText("作品")).toBeDefined();
}

describe("ContentPage", () => {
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

  it("never invents data when the lookup fails", async () => {
    mocks.status.mockResolvedValue(configured);
    mocks.source.mockRejectedValue(new Error("not found"));
    render(<ContentPage />);
    expect(await screen.findByText("Find source")).toBeDefined();
    fireEvent.change(screen.getByLabelText("Source id"), { target: { value: "nope" } });
    fireEvent.click(screen.getByRole("button", { name: "Find source" }));
    expect(await screen.findByRole("alert")).toBeDefined();
    expect(screen.queryByText("作品")).toBeNull();
  });

  it("previews an inbox entry before confirming the import and surfaces the published revision", async () => {
    mocks.status.mockResolvedValue(configured);
    mocks.previewInbox.mockResolvedValue({
      name: "book.epub", format: "epub", chapters: 3, title: "Издание", creator: "Автор",
      language: "ru", duplicates: [{ where: "library", work_id: "w1", title: "Издание" }],
    });
    mocks.importInbox.mockResolvedValue({
      name: "book.epub", status: "imported", chapters: 3, revision_id: "rev9",
    });
    render(<ContentPage />);
    fireEvent.change(await screen.findByLabelText("Inbox entry name"), { target: { value: "book.epub" } });
    fireEvent.click(screen.getByRole("button", { name: "Preview entry" }));
    expect(await screen.findByText(/3 chapter/)).toBeDefined();
    // The duplicate is surfaced, not silently merged.
    expect(screen.getByText(/Duplicate title candidates/)).toBeDefined();
    // Confirming requires provider and source id; without them nothing is posted.
    fireEvent.click(screen.getByRole("button", { name: "Confirm import" }));
    expect(mocks.importInbox).not.toHaveBeenCalled();
    // With a source selected, the confirmed import carries the override flag
    // and the language detected by the preview, not a hardcoded default.
    fireEvent.change(screen.getByLabelText("Source id"), { target: { value: "n2166fe" } });
    fireEvent.click(screen.getByRole("button", { name: "Confirm import" }));
    expect(await screen.findByText(/Imported revision rev9/)).toBeDefined();
    expect(mocks.importInbox).toHaveBeenCalledWith(expect.objectContaining({
      name: "book.epub", source_id: "n2166fe", language: "ru", override_duplicates: false,
    }));
  });

  it("surfaces the real quarantine reason from the server error instead of a generic notice", async () => {
    mocks.status.mockResolvedValue(configured);
    mocks.previewInbox.mockResolvedValue({
      name: "dup.epub", format: "epub", chapters: 2, title: "Издание",
      duplicates: [{ where: "library", work_id: "w1", title: "Издание" }],
    });
    // The real server rejects a quarantined import with the reason file text
    // (library.InboxImportResult is dropped on the error path), so the UI
    // must surface that error verbatim rather than inventing a status.
    mocks.importInbox.mockRejectedValue(new ApiError(
      "invalid_argument", 400,
      "library: invalid input: duplicate title candidates found (1); re-import with duplicate override to publish anyway",
      false,
    ));
    render(<ContentPage />);
    fireEvent.change(await screen.findByLabelText("Inbox entry name"), { target: { value: "dup.epub" } });
    fireEvent.click(screen.getByRole("button", { name: "Preview entry" }));
    expect(await screen.findByText(/2 chapter/)).toBeDefined();
    fireEvent.change(screen.getByLabelText("Source id"), { target: { value: "n2166fe" } });
    fireEvent.click(screen.getByRole("button", { name: "Confirm import" }));
    expect((await screen.findByRole("alert")).textContent).toMatch(
      /duplicate title candidates found \(1\); re-import with duplicate override/,
    );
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
    fireEvent.click(screen.getByRole("button", { name: "Enable automatic downloads" }));
    expect(await screen.findByText("Automatic download policy enabled")).toBeDefined();
    expect(mocks.setPolicy).toHaveBeenCalledWith({
      provider: "narou", source_id: "n2166fe", mode: "automatic", enabled: true,
    });
    fireEvent.click(screen.getByRole("button", { name: "Request download update" }));
    expect(await screen.findByText(/Download job job1 created \(queued\)/)).toBeDefined();
    // The job names real chapters from the current inventory; the UI never
    // posts an empty chapter list the server would reject.
    expect(mocks.createJob).toHaveBeenCalledWith(expect.objectContaining({
      provider: "narou", source_id: "n2166fe",
      missing_chapters: [], refresh_chapters: [1, 2, 3], remove_chapters: [],
      trigger: "manual", max_attempts: 3,
    }));
  });

  it("keeps the download update disabled without a readable inventory", async () => {
    await renderWithSource(sourceViewNoRevision());
    expect((screen.getByRole("button", { name: "Request download update" }) as HTMLButtonElement).disabled).toBe(true);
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
    fireEvent.change(await screen.findByLabelText("Source id"), { target: { value: "n2166fe" } });
    fireEvent.change(screen.getByLabelText("Edition id to bind"), { target: { value: "e9" } });
    fireEvent.click(screen.getByRole("button", { name: "Bind source to edition" }));
    expect(await screen.findByText("Source bound")).toBeDefined();
    expect(mocks.bind).toHaveBeenCalledWith(expect.objectContaining({
      provider: "narou", source_id: "n2166fe", edition_id: "e9", language: "ja",
    }));
    // Without an edition id nothing is posted.
    vi.clearAllMocks();
    fireEvent.change(screen.getByLabelText("Edition id to bind"), { target: { value: "" } });
    fireEvent.click(screen.getByRole("button", { name: "Bind source to edition" }));
    expect(mocks.bind).not.toHaveBeenCalled();
  });
});
