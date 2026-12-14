// Content library screen: the unconfigured state, the configured source
// lookup and the explicit mutation actions. The API module is mocked; the
// browser never sees a bearer key.
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ContentPage } from "./ContentPage";
import type { LibraryStatusWire, SourceViewWire } from "./contentApi";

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
}));

const unconfigured: LibraryStatusWire = { configured: false, library_root_configured: false };
const configured: LibraryStatusWire = { configured: true, library_root_configured: true };

function sourceView(): SourceViewWire {
  return {
    source: {
      id: "s1", provider: "narou", external_id: "n2166fe", edition_id: "e1",
      language: "ja", title: "作品", current_revision: "rev1",
    },
    current_inventory: { chapters: [{ number: 1, filename: "0001.txt", source_sha256: "abc" }] },
    revisions: [{ id: "rev1", inventory_sha256: "abc", chapter_count: 1, published_at: "2026-12-02T00:00:00Z" }],
  };
}

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

describe("ContentPage", () => {
  it("degrades cleanly when the library is unconfigured", async () => {
    mocks.status.mockResolvedValue(unconfigured);
    render(<ContentPage />);
    expect(await screen.findByText("Content library not configured")).toBeDefined();
    expect(screen.queryByText("Manual import")).toBeNull();
  });

  it("shows a configured source and its chapters", async () => {
    mocks.status.mockResolvedValue(configured);
    mocks.source.mockResolvedValue(sourceView());
    render(<ContentPage />);
    fireEvent.change(await screen.findByLabelText("Source id"), { target: { value: "n2166fe" } });
    fireEvent.click(screen.getByRole("button", { name: "Find source" }));
    expect(await screen.findByText("作品")).toBeDefined();
    expect(screen.getByText(/0001\.txt/)).toBeDefined();
  });

  it("never invents data when the lookup fails", async () => {
    mocks.status.mockResolvedValue(configured);
    mocks.source.mockRejectedValue(new Error("not found"));
    render(<ContentPage />);
    expect(await screen.findByText("Find source")).toBeDefined();
    expect(screen.queryByText("作品")).toBeNull();
  });

  it("previews an inbox entry before confirming the import", async () => {
    mocks.status.mockResolvedValue(configured);
    mocks.previewInbox.mockResolvedValue({
      name: "book.epub", format: "epub", chapters: 3, title: "Издание", creator: "Автор",
      language: "ja", duplicates: [{ where: "library", work_id: "w1", title: "Издание" }],
    });
    mocks.importInbox.mockResolvedValue({
      name: "book.epub", status: "imported", chapters: 3, revision_id: "rev9", quarantine: null, reason: null,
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
    // With a source selected, the confirmed import carries the override flag.
    fireEvent.change(screen.getByLabelText("Source id"), { target: { value: "n2166fe" } });
    fireEvent.click(screen.getByRole("button", { name: "Confirm import" }));
    expect(await screen.findByText("Import requested")).toBeDefined();
    expect(mocks.importInbox).toHaveBeenCalledWith(expect.objectContaining({
      name: "book.epub", source_id: "n2166fe", override_duplicates: false,
    }));
  });

  it("imports an external translation bound to the confirmed revision", async () => {
    mocks.status.mockResolvedValue(configured);
    mocks.source.mockResolvedValue(sourceView());
    mocks.importTranslation.mockResolvedValue({
      id: "tv1", edition_id: "e1", language: "ru", source_revision: "rev1",
      origin: "imported", status: "draft",
    });
    render(<ContentPage />);
    fireEvent.change(await screen.findByLabelText("Source id"), { target: { value: "n2166fe" } });
    fireEvent.click(screen.getByRole("button", { name: "Find source" }));
    expect(await screen.findByText("作品")).toBeDefined();
    fireEvent.change(screen.getByLabelText("Edition id"), { target: { value: "e1" } });
    fireEvent.change(screen.getByLabelText("Translated text"), { target: { value: "первая глава" } });
    fireEvent.click(screen.getByRole("button", { name: "Import external translation" }));
    expect(await screen.findByText("External translation imported")).toBeDefined();
    expect(mocks.importTranslation).toHaveBeenCalledWith(expect.objectContaining({
      edition_id: "e1", provider: "narou", source_id: "n2166fe", source_revision: "rev1",
      language: "ru", chapters: [{ number: 1, text: "первая глава" }],
    }));
  });
});
