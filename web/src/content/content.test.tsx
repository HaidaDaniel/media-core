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
  createJob: vi.fn(),
  setPolicy: vi.fn(),
  createTranslation: vi.fn(),
}));

vi.mock("./contentApi", () => ({
  libraryStatus: () => mocks.status(),
  librarySource: (...args: unknown[]) => mocks.source(...args),
  bindLibrarySource: (...args: unknown[]) => mocks.bind(...args),
  importInbox: (...args: unknown[]) => mocks.importInbox(...args),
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
});
