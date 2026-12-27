// The release-history panel: the bounded projection of an edition's imported
// releases, each row labeled by the exact publication it came from, the
// producer's fields only (no fabrication, counts never summed), the empty
// state, and graceful degradation when the read is unavailable.
import { act, cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { ApiError } from "../../api/client";
import { ReleasesPanel } from "./ReleasesPanel";
import type { ReleaseProjectionWire } from "../../api/releases";

const { mockListReleases, mockBinding, mockRebind, mockRevoke } = vi.hoisted(() => ({
  mockListReleases: vi.fn(), mockBinding: vi.fn(), mockRebind: vi.fn(), mockRevoke: vi.fn(),
}));

vi.mock("../../api/releases", () => ({
  listReleases: (...args: unknown[]) => mockListReleases(...args),
  getReleaseBinding: mockBinding,
  rebindRelease: mockRebind,
  revokeRelease: mockRevoke,
}));

function projection(
  overrides: Partial<ReleaseProjectionWire> & { event_id: string },
): ReleaseProjectionWire {
  return {
    event_type: "release.added",
    namespace: "release-watcher",
    publication_id: `pub-${overrides.event_id}`,
    edition_id: "e-1",
    work_id: "w-1",
    release_id: null,
    release_number: "1",
    release_title: "Chapter 1",
    release_url: null,
    current_count: 1,
    count_delta: 1,
    source_time: "2026-01-02T00:00:00Z",
    detection_time: null,
    created_at: "2026-01-02T00:00:01Z",
    ...overrides,
  };
}

beforeEach(() => {
  vi.resetAllMocks();
  mockListReleases.mockResolvedValue({ items: [], next_cursor: null, total: 0 });
});

afterEach(() => {
  cleanup();
});

describe("releases panel", () => {
  it("lists the edition's releases labeled by their exact publication", async () => {
    mockListReleases.mockResolvedValueOnce({
      items: [
        projection({
          event_id: "evt-1",
          release_number: "7",
          release_title: "Chapter 7",
          publication_id: "pub-alpha",
          current_count: null,
          count_delta: null,
        }),
        projection({
          event_id: "evt-2",
          release_number: "8",
          release_title: "Chapter 8",
          publication_id: "pub-beta",
          current_count: null,
          count_delta: null,
        }),
      ],
      next_cursor: null,
      total: 2,
    });
    render(<ReleasesPanel editionId="e-1" />);
    expect(await screen.findByText("2 releases")).not.toBeNull();
    // Each row is labeled by the publication it came from.
    expect(screen.getByText("from pub-alpha")).not.toBeNull();
    expect(screen.getByText("from pub-beta")).not.toBeNull();
    // The producer's fields are rendered, not fabricated.
    expect(screen.getByText("#7 · Chapter 7")).not.toBeNull();
    expect(screen.getByText("#8 · Chapter 8")).not.toBeNull();
    // The read is bounded.
    expect(mockListReleases).toHaveBeenCalledWith("e-1", 50);
  });

  it("never sums counts across publications; each label stays separate", async () => {
    mockListReleases.mockResolvedValueOnce({
      items: [
        projection({ event_id: "evt-1", publication_id: "pub-a", current_count: 3, count_delta: 1 }),
        projection({ event_id: "evt-2", publication_id: "pub-b", current_count: 5, count_delta: 1 }),
      ],
      next_cursor: null,
      total: 2,
    });
    render(<ReleasesPanel editionId="e-1" />);
    expect(await screen.findByText("2 releases")).not.toBeNull();
    // The counts are shown per row, exactly as sent; no combined total.
    expect(screen.getByText(/count 3/)).not.toBeNull();
    expect(screen.getByText(/count 5/)).not.toBeNull();
    expect(screen.queryByText(/count 8/)).toBeNull();
  });

  it("shows the empty state when nothing is bound", async () => {
    render(<ReleasesPanel editionId="e-1" />);
    expect(
      await screen.findByText("No imported releases are bound to this edition."),
    ).not.toBeNull();
  });

  it("degrades to a note when the read is unavailable, without an error role", async () => {
    mockListReleases.mockRejectedValueOnce(
      new ApiError("internal_error", 0, "the API is unreachable", true),
    );
    render(<ReleasesPanel editionId="e-1" />);
    expect(await screen.findByText(/Release history is unavailable/)).not.toBeNull();
    expect(screen.queryByRole("alert")).toBeNull();
    expect(screen.queryAllByRole("listitem").length).toBe(0);
  });
});

describe("opaque cursors and publication corrections", () => {
  const item = projection({ event_id: "51", namespace: "vendor&A", publication_id: "a:b" });
  const active = { ...item, state: "active", id: "link-1" };
  const bound = { items: [item], next_cursor: null, total: 1 };
  const click = (name: string) => fireEvent.click(screen.getByRole("button", { name }));

  it("retries the same opaque page, keeps a way back and ignores missing identities", async () => {
    const token = "server?only+ | /==";
    mockListReleases.mockResolvedValueOnce({ ...bound, next_cursor: token })
      .mockRejectedValueOnce(new Error())
      .mockResolvedValueOnce({ ...bound, items: [{ ...item, publication_id: undefined }] })
      .mockResolvedValueOnce(bound);
    render(<ReleasesPanel editionId="e-1" />);
    fireEvent.click(await screen.findByRole("button", { name: "Next releases" }));
    expect(await screen.findByText(/Release history is unavailable/)).not.toBeNull();
    click("Reload");
    expect(await screen.findByText("from 51")).not.toBeNull();
    expect(screen.queryByRole("button", { name: "Revoke" })).toBeNull();
    click("Previous releases");
    expect(await screen.findByText("from a:b")).not.toBeNull();
    expect(mockListReleases.mock.calls).toEqual([
      ["e-1", 50], ["e-1", 50, token], ["e-1", 50, token], ["e-1", 50],
    ]);
  });

  it("rechecks the binding and refreshes both mounted edition projections exactly once", async () => {
    let moved = false;
    mockListReleases.mockImplementation(async (edition: string) => (edition === "e-1") !== moved
      ? { ...bound, items: [{ ...item, edition_id: edition }] } : { ...bound, total: 0, items: [] });
    mockBinding.mockResolvedValue({ active });
    mockRebind.mockImplementation(async () => { moved = true; });
    render(<><ReleasesPanel editionId="e-1" /><ReleasesPanel editionId="e-2" /></>);
    fireEvent.click(await screen.findByRole("button", { name: "Rebind" }));
    const input = screen.getByLabelText("New edition id");
    fireEvent.change(input, { target: { value: "e-1" } });
    click("Confirm rebind");
    expect(mockRebind).not.toHaveBeenCalled();
    fireEvent.change(input, { target: { value: "e-2" } });
    const confirm = screen.getByRole("button", { name: "Confirm rebind" }) as HTMLButtonElement;
    await waitFor(() => expect(confirm.disabled).toBe(false));
    act(() => { confirm.click(); confirm.click(); });
    await waitFor(() => expect(mockListReleases).toHaveBeenCalledTimes(4));
    expect(mockBinding.mock.calls).toEqual([["vendor&A", "a:b"], ["vendor&A", "a:b"]]);
    expect(mockRebind).toHaveBeenCalledTimes(1);
    expect(mockRebind).toHaveBeenCalledWith({ namespace: "vendor&A", publicationId: "a:b", editionId: "e-2" });
    expect(screen.getAllByText(/Releases rebound/)).toHaveLength(2);
    expect(screen.getByText("from a:b")).not.toBeNull();
    expect(screen.queryByRole("dialog")).toBeNull();
  });

  it("does not act on another edition after navigation during the confirmation read", async () => {
    let finish!: (result: { active: typeof active }) => void;
    mockListReleases.mockResolvedValueOnce(bound);
    mockBinding.mockResolvedValueOnce({ active }).mockImplementationOnce(() =>
      new Promise(resolve => { finish = resolve; }));
    const view = render(<ReleasesPanel editionId="e-1" />);
    fireEvent.click(await screen.findByRole("button", { name: "Revoke" }));
    const confirm = screen.getByRole("button", { name: "Confirm revoke" }) as HTMLButtonElement;
    await waitFor(() => expect(confirm.disabled).toBe(false));
    fireEvent.click(confirm);
    expect(mockBinding).toHaveBeenCalledTimes(2);
    view.rerender(<ReleasesPanel editionId="e-2" />);
    await act(async () => finish({ active }));
    expect(mockRevoke).not.toHaveBeenCalled();
    expect(screen.queryByRole("dialog")).toBeNull();
    expect(screen.queryByText("from a:b")).toBeNull();
  });
});
