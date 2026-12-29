// The rediscovered library surface: poster grid by default, a persisted
// grid/list URL toggle, media-type quick tabs, optional cover rendering with
// a neutral placeholder, and an explicit (never automatic) cover lookup.
import { act, cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type { JSX } from "react";
import { MemoryRouter, useLocation } from "react-router-dom";
import type { LibraryListWire, TitleWire, WorkCardWire } from "./libraryApi";
import { Notifications } from "../ui/Notifications";
import { LibraryPage } from "./LibraryPage";

const { mockListWorks, mockEditionConsumption, mockFindMissing, mockSelect } = vi.hoisted(() => ({
  mockListWorks: vi.fn(),
  mockEditionConsumption: vi.fn(),
  mockFindMissing: vi.fn(),
  mockSelect: vi.fn(),
}));

vi.mock("./libraryApi", () => ({
  listWorks: (...args: unknown[]) => mockListWorks(...args),
  editionConsumption: (...args: unknown[]) => mockEditionConsumption(...args),
}));

vi.mock("../artwork/artworkApi", async (importOriginal) => {
  const actual = await importOriginal<typeof import("../artwork/artworkApi")>();
  return {
    ...actual,
    findMissingCovers: (...args: unknown[]) => mockFindMissing(...args),
    selectArtwork: (...args: unknown[]) => mockSelect(...args),
  };
});

function title(text: string): TitleWire {
  return {
    id: `t-${text}`,
    text,
    language: "en",
    kind: "original",
    preferred: true,
    provenance: "manual",
  };
}

function card(overrides: Partial<WorkCardWire> = {}): WorkCardWire {
  return {
    work_id: "w-1",
    revision: 0,
    created_at: "2026-01-01T00:00:00Z",
    updated_at: "2026-01-01T00:00:00Z",
    archived_at: null,
    titles: [title("Static Bloom")],
    editions: [{ id: "e-1", kind: "manga", language: "en", revision: 0 }],
    matched_edition_ids: [],
    ...overrides,
  };
}

function payload(items: WorkCardWire[]): LibraryListWire {
  return { items, next_cursor: null, total: items.length };
}

function LocationProbe(): JSX.Element {
  const location = useLocation();
  return <span data-testid="url">{location.pathname + location.search}</span>;
}

function renderPage(path = "/"): void {
  render(
    <MemoryRouter initialEntries={[path]}>
      <Notifications><LibraryPage /></Notifications>
      <LocationProbe />
    </MemoryRouter>,
  );
}

beforeEach(() => {
  vi.clearAllMocks();
  mockListWorks.mockResolvedValue(payload([card()]));
  mockEditionConsumption.mockResolvedValue("completed");
  mockFindMissing.mockResolvedValue({ items: [], next_cursor: "", total_missing: 0 });
});

afterEach(() => {
  cleanup();
});

describe("library grid and discovery", () => {
  it("prefers a Russian alias, keeps original names and opens linked history separately", async () => {
    mockListWorks.mockResolvedValueOnce(payload([card({ titles: [
      { ...title("夢見る男子は現実主義者"), language: "ja" },
      { ...title("The Dreaming Boy"), preferred: false },
      { ...title("Из мечтателя в реалиста"), language: "ru", preferred: false },
    ], labels: ["watcher", "anime", "light_novel"] })]));
    renderPage("/");
    const work = await screen.findByRole("link", { name: "Из мечтателя в реалиста" });
    expect(work.getAttribute("href")).toBe("/works/w-1");
    expect(screen.getByText("夢見る男子は現実主義者")).toBeTruthy();
    expect(screen.getByText("Ранобэ")).toBeTruthy();
    expect(screen.getByRole("link", { name: "Все названия" }).getAttribute("href")).toBe("/works/w-1#titles");
    expect(screen.getByRole("link", { name: /журнал проверок/ }).getAttribute("href")).toBe("/works/w-1#watch");
  });
  it("uses English when there is no Russian title", async () => {
    mockListWorks.mockResolvedValueOnce(payload([card({ titles: [
      { ...title("夢"), language: "ja" }, { ...title("A Dream"), preferred: false },
    ] })]));
    renderPage("/");
    expect(await screen.findByRole("link", { name: "A Dream" })).toBeTruthy();
  });
  it("defaults to the poster grid and persists the list alternative in the URL", async () => {
    renderPage("/");
    expect(await screen.findByText("Static Bloom")).not.toBeNull();
    expect(document.querySelector("ul.library-cards")).not.toBeNull();
    expect(screen.getByTestId("url").textContent).toBe("/");

    fireEvent.click(screen.getByRole("button", { name: "List view" }));
    await vi.waitFor(() => expect(screen.getByTestId("url").textContent).toBe("/?view=list"));
    expect(document.querySelector("ul.library-cards")).toBeNull();

    fireEvent.click(screen.getByRole("button", { name: "Grid view" }));
    await vi.waitFor(() => expect(screen.getByTestId("url").textContent).toBe("/"));
    expect(document.querySelector("ul.library-cards")).not.toBeNull();
  });

  it("restores a list URL as the list alternative", async () => {
    renderPage("/?view=list");
    expect(await screen.findByText("Static Bloom")).not.toBeNull();
    expect(document.querySelector("ul.library-cards")).toBeNull();
    expect(screen.getByRole("button", { name: "Grid view" })).not.toBeNull();
  });

  it("uses the media-type quick tabs as the same kind filter", async () => {
    renderPage("/");
    expect(await screen.findByText("Static Bloom")).not.toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "anime" }));
    await vi.waitFor(() =>
      expect(mockListWorks).toHaveBeenLastCalledWith(expect.objectContaining({ kind: ["anime"] })),
    );
    expect(screen.getByTestId("url").textContent).toBe("/?kind=anime");
    fireEvent.click(screen.getByRole("button", { name: "anime" }));
    await vi.waitFor(() => expect(screen.getByTestId("url").textContent).toBe("/"));
  });

  it.each(["/", "/?view=list"])("keeps independent work, edition, source and tag links on %s", async (path) => {
    mockListWorks.mockResolvedValue(payload([card({
      tags: ["a & b", "second", "third"],
      artwork: { id: "a", image_url: "/api/v1/artwork/a/image", provider: "kitsu", attribution_url: "https://kitsu.io/" },
    })]));
    renderPage(path);
    const tile = (await screen.findByText("Static Bloom")).closest("article")!;
    const links = within(tile);
    expect(links.getByRole("link", { name: "Static Bloom" }).getAttribute("href")).toBe("/works/w-1");
    expect(links.getByRole("link", { name: "Cover source" }).getAttribute("href")).toBe("https://kitsu.io/");
    expect(links.getByRole("link", { name: /manga/ }).getAttribute("href")).toBe("/editions/e-1");
    expect(links.getByText("+1")).not.toBeNull();
    const tagLink = links.getByRole("link", { name: "#a & b" });
    expect(tagLink.getAttribute("href")).toBe("/?tag=a%20%26%20b");
    expect(tile.querySelector("a a")).toBeNull();
    fireEvent.click(tagLink);
    await vi.waitFor(() => expect(mockListWorks).toHaveBeenLastCalledWith(expect.objectContaining({ tags: ["a & b"] })));
  });

  it("renders supplied cover images and a neutral placeholder otherwise", async () => {
    mockListWorks.mockResolvedValueOnce(
      payload([
        card({
          work_id: "w-covered",
          titles: [title("Covered")],
          artwork: {
            id: "a-1",
            image_url: "/api/v1/artwork/preview/tok-9/image",
            provider: "kitsu",
            attribution_url: "https://kitsu.app",
          },
        }),
        card({ work_id: "w-bare", titles: [title("Bare")] }),
      ]),
    );
    renderPage("/");
    expect(await screen.findByText("Covered")).not.toBeNull();
    expect(
      document.querySelector('img[src="/api/v1/artwork/preview/tok-9/image"]'),
    ).not.toBeNull();
    expect(screen.getAllByRole("img", { name: /No cover available/ }).length).toBeGreaterThan(0);
    expect(document.querySelectorAll("article.work-card").length).toBe(2);
  });

  it("never requests missing covers until the user asks and never selects automatically", async () => {
    renderPage("/");
    expect(await screen.findByText("Static Bloom")).not.toBeNull();
    expect(mockFindMissing).not.toHaveBeenCalled();
    expect(mockSelect).not.toHaveBeenCalled();
    const panel = screen.getByRole("region", { name: "Cover discovery" });
    fireEvent.click(within(panel).getByRole("button", { name: "Find missing covers" }));
    await vi.waitFor(() => expect(mockFindMissing).toHaveBeenCalledWith({ limit: 5, cursor: "" }, expect.any(AbortSignal)));
    expect(mockSelect).not.toHaveBeenCalled();
  });

  it("shows the chosen cover on the matching card and updates the missing count after saving", async () => {
    mockListWorks.mockResolvedValueOnce(payload([card(), card({ work_id: "w-2", titles: [title("Other")] })]));
    mockFindMissing.mockResolvedValueOnce({
      items: [{
        work: { id: "w-1", title: "Static Bloom", kind: "manga" },
        status: "ambiguous",
        candidates: ["first", "second"].map((token) => ({
          title: token, kind: "manga", provider: "kitsu", external_id: token,
          preview_token: token, image_url: `/api/v1/artwork/preview/${token}/image`,
        })),
      }],
      next_cursor: "",
      total_missing: 2,
    });
    const image = "/api/v1/artwork/a-1/image";
    mockSelect.mockResolvedValueOnce({
      artwork: { id: "a-1", work_id: "w-1", title: "second", provider: "kitsu", image_url: image },
    });
    renderPage("/");
    expect(await screen.findByText("Static Bloom")).not.toBeNull();
    const panel = screen.getByRole("region", { name: "Cover discovery" });
    fireEvent.click(within(panel).getByRole("button", { name: "Find missing covers" }));
    const choices = await within(panel).findAllByRole("button", { name: "Use this cover" });
    fireEvent.click(choices[1]);
    expect(await within(panel).findByText("Cover saved: second")).not.toBeNull();
    expect(screen.getByText("Cover saved").parentElement?.textContent).toContain("Static Bloom");
    expect(mockSelect).toHaveBeenCalledWith({ work_id: "w-1", preview_token: "second", replace: false });
    expect(within(panel).getByText("1 checked · 1 missing now")).not.toBeNull();
    expect(panel.querySelector("img")?.getAttribute("src")).toBe(image);
    const cards = document.querySelectorAll("article.work-card");
    expect(cards[0]?.querySelector("img")?.getAttribute("src")).toBe(image);
    expect(cards[1]?.querySelector("img")).toBeNull();
  });

  it.each(["filter", "page"])("preserves a selection across an older %s response only", async (action) => {
    if (action === "page") {
      mockListWorks.mockResolvedValueOnce({
        ...payload([card({ work_id: "w-2", titles: [title("Other")] })]),
        total: 2,
        next_cursor: "more",
      });
    }
    mockFindMissing.mockResolvedValueOnce({
      items: [{
        work: { id: "w-1", title: "Static Bloom", kind: "manga" },
        status: "suggested",
        candidates: [{ title: "Volume", provider: "kitsu", preview_token: "pick" }],
      }],
      next_cursor: "",
      total_missing: 1,
    });
    const image = "/api/v1/artwork/a-1/image";
    mockSelect.mockResolvedValueOnce({
      artwork: { id: "a-1", work_id: "w-1", title: "Volume", provider: "kitsu", image_url: image },
    });
    renderPage("/");
    await screen.findByText(action === "page" ? "Other" : "Static Bloom");
    const panel = within(screen.getByRole("region", { name: "Cover discovery" }));
    fireEvent.click(panel.getByRole("button", { name: "Find missing covers" }));
    const choose = await panel.findByRole("button", { name: "Use this cover" });
    let finish!: (page: LibraryListWire) => void;
    mockListWorks.mockReturnValueOnce(new Promise<LibraryListWire>((resolve) => { finish = resolve; }));
    const more = action === "page";
    fireEvent.click(screen.getByRole("button", { name: more ? "Load more" : "manga" }));
    await screen.findByText(more ? "Loading more…" : "Updating…");
    fireEvent.click(choose);
    await panel.findByText("Cover saved: Volume");
    const src = () => document.querySelector("article.work-card img")?.getAttribute("src");
    expect(src()).toBe(more ? undefined : image);
    await act(async () => finish(payload([card()])));
    expect(screen.queryByText(more ? "Loading more…" : "Updating…")).toBeNull();
    expect(src()).toBe(image);
    fireEvent.click(screen.getByRole("button", { name: "manga" }));
    await vi.waitFor(() => expect(src()).toBeUndefined());
  });

  it("keeps failed picks available without carrying replacement consent into a fresh search", async () => {
    mockFindMissing.mockResolvedValue({
      items: [{
        work: { id: "w-1", title: "Static Bloom", kind: "manga" },
        status: "suggested",
        candidates: [{ title: "Volume", provider: "kitsu", preview_token: "pick" }],
      }],
      next_cursor: "",
      total_missing: 1,
    });
    let rejectSave: (err: Error) => void = () => {};
    mockSelect.mockReturnValueOnce(new Promise((_, reject) => { rejectSave = reject; }));
    renderPage("/");
    const panel = within(screen.getByRole("region", { name: "Cover discovery" }));
    fireEvent.click(panel.getByRole("button", { name: "Find missing covers" }));
    fireEvent.click(await panel.findByRole("checkbox"));
    const choose = panel.getByRole("button", { name: "Use this cover" });
    fireEvent.click(choose);
    fireEvent.click(choose);
    expect(mockSelect).toHaveBeenCalledTimes(1);
    expect(mockSelect).toHaveBeenCalledWith({ work_id: "w-1", preview_token: "pick", replace: true });
    rejectSave(new Error("offline"));
    expect(await panel.findByRole("alert")).not.toBeNull();
    expect(panel.getByText("1 checked · 1 missing now")).not.toBeNull();
    expect(choose.hasAttribute("disabled")).toBe(false);
    fireEvent.click(panel.getByRole("button", { name: "Start over" }));
    expect((await panel.findByRole("checkbox") as HTMLInputElement).checked).toBe(false);
  });

  it("shows a bounded progress line for an explicit second batch", async () => {
    mockFindMissing
      .mockResolvedValueOnce({
        items: [
          {
            work: { id: "w-2", title: "No Cover", kind: "book" },
            status: "not_found",
            candidates: [],
          },
        ],
        next_cursor: "cursor-1",
        total_missing: 7,
      })
      .mockResolvedValueOnce({ items: [], next_cursor: "", total_missing: 7 });
    renderPage("/");
    expect(await screen.findByText("Static Bloom")).not.toBeNull();
    const panel = screen.getByRole("region", { name: "Cover discovery" });
    fireEvent.click(within(panel).getByRole("button", { name: "Find missing covers" }));
    expect(await within(panel).findByText(/1 checked · 7 missing now/)).not.toBeNull();
    fireEvent.click(within(panel).getByRole("button", { name: "Check next 5" }));
    await vi.waitFor(() =>
      expect(mockFindMissing).toHaveBeenLastCalledWith({ limit: 5, cursor: "cursor-1" }, expect.any(AbortSignal)),
    );
  });
});
