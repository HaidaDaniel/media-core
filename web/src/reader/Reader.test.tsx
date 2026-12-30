import { useEffect } from "react";
import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter, Route, Routes, useNavigate } from "react-router-dom";
import { afterEach, expect, it, vi } from "vitest";
import { ApiError, get } from "../api/client";
import { Reader } from "./Reader";
import type { ReaderLocation, ReaderRenderer, RendererProps } from "./renderer";

vi.mock("../api/client", async importOriginal => ({
  ...await importOriginal<typeof import("../api/client")>(),
  get: vi.fn(),
}));

const revision = "a".repeat(64);
const chapter = {
  edition_id: "edition", source: { provider: "local", id: "book" }, revision,
  page: 1, limit: 50, total: 1, toc: [{ number: 3 }], chapter: 3, source_sha256: "b".repeat(64),
  text: "原文\r\nТекст",
};

function openReader(number = "3", renderer?: ReaderRenderer) {
  render(<MemoryRouter initialEntries={["/read/edition/local/book/" + revision + "/" + number]}>
    <Routes><Route path="/read/:edition/:provider/:source/:revision/:chapter" element={<Reader renderer={renderer} />} /></Routes>
  </MemoryRouter>);
}

function openReaderWithNavigation(number = "3", renderer?: ReaderRenderer) {
  function Controls() {
    const navigate = useNavigate();
    return <button onClick={() => navigate("/read/edition/local/book/" + revision + "/5")}>Go chapter 5</button>;
  }
  render(<MemoryRouter initialEntries={["/read/edition/local/book/" + revision + "/" + number]}>
    <Controls />
    <Routes><Route path="/read/:edition/:provider/:source/:revision/:chapter" element={<Reader renderer={renderer} />} /></Routes>
  </MemoryRouter>);
}

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

it("holds an unsupported alias without sending a request", () => {
  openReader("1.5");
  expect(screen.getByRole("alert").textContent).toContain("Invalid");
  expect(get).not.toHaveBeenCalled();
});

it("distinguishes empty content from text", async () => {
  vi.mocked(get).mockResolvedValueOnce({ ...chapter, total: 0, toc: [], text: "" });
  openReader();
  expect(screen.getByRole("status").textContent).toContain("Loading");
  await screen.findByText("No chapters available.");
  expect(screen.queryByRole("article")).toBeNull();
});

it("does not show a mismatched revision as readable", async () => {
  vi.mocked(get).mockResolvedValueOnce({ ...chapter, revision: "c".repeat(64) });
  openReader();
  await screen.findByRole("alert");
  expect(screen.queryByRole("article")).toBeNull();
});

it("can retry a missing chapter at precisely the original pin", async () => {
  vi.mocked(get).mockRejectedValueOnce(new ApiError("not_found", 404, "missing", false))
    .mockResolvedValueOnce(chapter);
  openReader();
  await screen.findByText("Chapter or revision missing.");
  fireEvent.click(screen.getByRole("button", { name: "Retry" }));
  const article = await screen.findByRole("article");
  expect(article.querySelectorAll("p")).toHaveLength(2);
  expect(vi.mocked(get).mock.calls.map(call => call[0])).toEqual(
    Array(2).fill("/library-browser/editions/edition/reader/local/book/" + revision + "?chapter=3&translations=1"),
  );
});

it("replaces the plain renderer through the renderer contract", async () => {
  const seen: RendererProps[] = [];
  const Fake = (props: RendererProps) => {
    seen.push(props);
    return <section aria-label="Fake renderer" data-theme={props.settings.theme}>
      {`${props.section.chapter}:${props.previous ?? "-"}:${props.next ?? "-"}:${props.section.sourceSha256}:${props.section.text}`}
    </section>;
  };
  const fake: ReaderRenderer = { id: "fake", label: "Fake", Component: Fake };
  vi.mocked(get).mockResolvedValueOnce({ ...chapter, previous: 1, next: 5 });
  openReader("3", fake);
  const region = await screen.findByLabelText("Fake renderer");
  expect(screen.queryByRole("article")).toBeNull();
  expect(region.textContent).toBe(`3:1:5:${chapter.source_sha256}:${chapter.text}`);
  fireEvent.change(screen.getByLabelText("Page theme"), { target: { value: "light" } });
  expect(screen.getByLabelText("Fake renderer").getAttribute("data-theme")).toBe("light");
  const last = seen.at(-1)!;
  expect(last.section.editionId).toBe("edition");
  expect(last.section.provider).toBe("local");
  expect(last.section.sourceId).toBe("book");
  expect(last.section.revision).toBe(revision);
  expect(last.previous).toBe(1);
  expect(last.next).toBe(5);
  expect(vi.mocked(get)).toHaveBeenCalledTimes(1);
});

it("unmounts the old renderer and ignores late location callbacks after switching chapters", async () => {
  const callbacks = new Map<number, ((location: ReaderLocation) => void) | undefined>();
  const unmounted: number[] = [];
  const renders = new Map<number, number>();
  const Fake = ({ section, location, onLocationChange }: RendererProps) => {
    renders.set(section.chapter, (renders.get(section.chapter) ?? 0) + 1);
    callbacks.set(section.chapter, onLocationChange);
    useEffect(() => () => { unmounted.push(section.chapter); }, [section.chapter]);
    return <div data-testid="fake-location">
      {section.chapter}:{location ? `${location.paragraph}@${location.offset}` : "none"}
    </div>;
  };
  const fake: ReaderRenderer = { id: "fake", label: "Fake", Component: Fake };
  vi.mocked(get)
    .mockResolvedValueOnce({ ...chapter, previous: 1, next: 5 })
    .mockResolvedValueOnce({ ...chapter, chapter: 5, toc: [{ number: 5 }], previous: 3, total: 2, text: "Пять" });
  openReaderWithNavigation("3", fake);
  expect((await screen.findByTestId("fake-location")).textContent).toBe("3:none");
  act(() => { callbacks.get(3)?.({ paragraph: 1, offset: 3 }); });
  expect(screen.getByTestId("fake-location").textContent).toBe("3:1@3");
  fireEvent.click(screen.getByRole("button", { name: "Go chapter 5" }));
  expect((await screen.findByTestId("fake-location")).textContent).toBe("5:none");
  expect(unmounted).toContain(3);
  const before = renders.get(5) ?? 0;
  act(() => { callbacks.get(3)?.({ paragraph: 0, offset: 0 }); });
  expect(screen.getByTestId("fake-location").textContent).toBe("5:none");
  expect(renders.get(5)).toBe(before);
});

it("ignores callbacks from an earlier visit to the same pinned chapter", async () => {
  let old: RendererProps["onLocationChange"];
  const Fake = ({ section, location, onLocationChange }: RendererProps) => {
    if (section.chapter === 3 && !old) old = onLocationChange;
    return <div data-testid="location">{section.chapter}:{location?.paragraph ?? "none"}</div>;
  };
  vi.mocked(get).mockResolvedValueOnce({ ...chapter, next: 5 })
    .mockResolvedValueOnce({ ...chapter, chapter: 5, previous: 3, toc: [{ number: 5 }], text: "Пять" })
    .mockResolvedValueOnce({ ...chapter, next: 5 });
  openReaderWithNavigation("3", { id: "fake", label: "Fake", Component: Fake });
  expect((await screen.findByTestId("location")).textContent).toBe("3:none");
  expect(old).toBeDefined();
  fireEvent.click(screen.getByRole("button", { name: "Go chapter 5" }));
  expect((await screen.findByTestId("location")).textContent).toBe("5:none");
  fireEvent.click(screen.getByRole("link", { name: "Previous chapter" }));
  expect((await screen.findByTestId("location")).textContent).toBe("3:none");
  act(() => { old?.({ paragraph: 1, offset: 2 }); });
  expect(screen.getByTestId("location").textContent).toBe("3:none");
});

it("retries a missing revision at the pin and ignores its late response after the route changes", async () => {
  let resolveRetry!: (value: typeof chapter) => void;
  const retry = new Promise<typeof chapter>(resolve => { resolveRetry = resolve; });
  const chapter5 = { ...chapter, chapter: 5, toc: [{ number: 5 }], previous: 3, total: 2, text: "Пять" };
  vi.mocked(get)
    .mockRejectedValueOnce(new ApiError("not_found", 404, "missing", false))
    .mockReturnValueOnce(retry)
    .mockResolvedValueOnce(chapter5);
  openReaderWithNavigation("3");
  await screen.findByText("Chapter or revision missing.");
  fireEvent.click(screen.getByRole("button", { name: "Retry" }));
  expect(vi.mocked(get)).toHaveBeenCalledTimes(2);
  fireEvent.click(screen.getByRole("button", { name: "Go chapter 5" }));
  expect(await screen.findByRole("heading", { name: "Chapter 5" })).toBeTruthy();
  expect(screen.getByText("Пять")).toBeTruthy();
  await act(async () => { resolveRetry(chapter); await retry; });
  expect(screen.getByRole("heading", { name: "Chapter 5" })).toBeTruthy();
  expect(screen.queryByText("Текст")).toBeNull();
  expect(vi.mocked(get)).toHaveBeenCalledTimes(3);
});

it.each(["pending", "stale", "missing", "removed"])("explains %s without substituting original text", async status => {
  vi.mocked(get).mockResolvedValueOnce({ ...chapter, text: undefined, chapter_key: "key",
    translation: { chapter_key: "key", original_available: status !== "removed", status } });
  openReader("3?language=ru");
  const panel = await screen.findByLabelText("Translation unavailable");
  expect(panel.textContent?.toLowerCase()).toContain(status === "missing" ? "no published" : status);
  expect(!!screen.queryByText("Read original")).toBe(status !== "removed");
  expect(screen.queryByRole("article")).toBeNull();
});

it.each(["language=ru&language=en", "selection=1", "language=ru&selection=0", "language=ru&selection=1.2"])(
  "rejects an ambiguous publication query %s before requesting text", search => {
    openReader("3?" + search);
    expect(screen.getByRole("alert").textContent).toContain("Invalid");
    expect(get).not.toHaveBeenCalled();
  });

it("rejects another publication even when the URL matches the chapter and language", async () => {
  vi.mocked(get).mockResolvedValueOnce({ ...chapter, chapter_key: "key", translation: {
    language: "ru", selection: 4, chapter_key: "key", status: "selected", original_available: true,
    source_sha256: chapter.source_sha256, version_id: "four", blob_sha256: "c".repeat(64) } });
  openReader("3?key=key&language=ru&selection=2");
  await screen.findByRole("alert");
  expect(screen.queryByRole("article")).toBeNull();
});

it("leaves reading available without allowing completion after a position read fails", async () => {
  vi.mocked(get).mockResolvedValueOnce({ ...chapter, chapter_key:"third" }).mockRejectedValueOnce(new Error("offline"));
  openReader();
  await screen.findByText(/Сохранение отключено/);
  expect(await screen.findByRole("article")).toBeTruthy();
  expect((screen.getByRole("button",{name:"Отметить главу прочитанной"}) as HTMLButtonElement).disabled).toBe(true);
});

it("keeps an outdated original readable without suggesting a restart into the obsolete revision", async () => {
  vi.mocked(get).mockResolvedValueOnce({ ...chapter, chapter_key:"third" }).mockResolvedValueOnce({
    revision:1, edition_revision:1, completed:0, relocation_required:true,
    anchor:{provider:"local", source_id:"book", content_revision:revision, chapter_key:"third", chapter:3},
  });
  openReader();
  await screen.findByText(/Архивная редакция/);
  expect(await screen.findByRole("article")).toBeTruthy();
  expect(screen.queryByRole("button",{name:"Начать главу заново"})).toBeNull();
});
