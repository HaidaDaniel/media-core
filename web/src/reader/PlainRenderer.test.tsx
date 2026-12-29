import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { PlainRenderer } from "./PlainRenderer";
import {
  normalizeReaderLocation,
  readerLocationsEqual,
  readerParagraphLength,
  splitReaderParagraphs,
  type ReaderSettings,
  type VerifiedSection,
} from "./renderer";

const settings: ReaderSettings = { theme: "dark", size: 1.15, spacing: 1.8, width: 44 };
const revision = "a".repeat(64);

function section(text: string): VerifiedSection {
  return {
    editionId: "edition",
    provider: "local",
    sourceId: "book",
    revision,
    chapter: 3,
    sourceSha256: "b".repeat(64),
    text,
  };
}

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
});

it("renders literal mixed scripts, blank lines, emoji and a very long paragraph", () => {
  const long = "Ж".repeat(240);
  const literal = "<ruby>漢字<rt>かんじ</rt></ruby> 😀";
  const text = "第一章".repeat(120) + "\n\n" + literal + "\n\n" + long;
  render(<PlainRenderer section={section(text)} previous={1} next={9} settings={settings} />);
  const article = screen.getByRole("article", { name: "Original text" });
  const paragraphs = Array.from(article.querySelectorAll("p"));
  expect(paragraphs).toHaveLength(5);
  expect(paragraphs.map(paragraph => paragraph.dataset.paragraphIndex)).toEqual(["0", "1", "2", "3", "4"]);
  expect(paragraphs[0].textContent).toBe("第一章".repeat(120));
  expect(paragraphs[1].textContent).toBe("");
  expect(paragraphs[2].textContent).toBe(literal);
  expect(paragraphs[3].textContent).toBe("");
  expect(paragraphs[4].textContent).toBe(long);
  expect(article.querySelector("ruby, rt, script, img")).toBeNull();
});

it("keeps logical paragraph and Unicode code-point offset units for mixed scripts", () => {
  expect(splitReaderParagraphs("a\r\n\r\nb\nc")).toEqual(["a", "", "b", "c"]);
  const text = "あ😀е\n\n🙂x";
  const first = splitReaderParagraphs(text)[0];
  expect(first.length).toBe(4);
  expect(Array.from(first)).toEqual(["あ", "😀", "е"]);
  expect(readerParagraphLength(first)).toBe(3);
  expect(normalizeReaderLocation(text, { paragraph: 0, offset: 2 })).toEqual({ paragraph: 0, offset: 2 });
  expect(normalizeReaderLocation(text, { paragraph: 0, offset: 99 })).toEqual({ paragraph: 0, offset: 3 });
  expect(normalizeReaderLocation(text, { paragraph: -1, offset: -1 })).toEqual({ paragraph: 0, offset: 0 });
  expect(normalizeReaderLocation(text, { paragraph: 99, offset: 99 })).toEqual({ paragraph: 2, offset: 2 });
  expect(readerLocationsEqual({ paragraph: 1, offset: 2 }, { paragraph: 1, offset: 2 })).toBe(true);
  expect(readerLocationsEqual(undefined, { paragraph: 0, offset: 0 })).toBe(false);
});

it("reports visible paragraph changes and releases its listeners on unmount", () => {
  const rects = new Map<number, { top: number; bottom: number }>();
  vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockImplementation(function (this: HTMLElement) {
    const index = Number(this.dataset.paragraphIndex ?? -1);
    const box = rects.get(index) ?? { top: index * 100, bottom: (index + 1) * 100 };
    return {
      x: 0, y: box.top, top: box.top, left: 0, right: 100, bottom: box.bottom,
      width: 100, height: box.bottom - box.top, toJSON: () => ({}),
    } as DOMRect;
  });
  const onLocationChange = vi.fn();
  const { unmount } = render(<PlainRenderer
    section={section("one\n\ntwo\nthree")}
    settings={settings}
    onLocationChange={onLocationChange}
  />);
  expect(onLocationChange).not.toHaveBeenCalled();

  for (let i = 0; i < 4; i++) {
    const top = window.innerHeight + i * 100;
    rects.set(i, { top, bottom: top + 100 });
  }
  fireEvent.scroll(window);
  expect(onLocationChange).not.toHaveBeenCalled();

  rects.set(0, { top: -200, bottom: -100 });
  rects.set(1, { top: -100, bottom: 0 });
  rects.set(2, { top: 0, bottom: 100 });
  rects.set(3, { top: 100, bottom: 200 });
  fireEvent.scroll(window);
  expect(onLocationChange).toHaveBeenCalledTimes(1);
  expect(onLocationChange).toHaveBeenLastCalledWith({ paragraph: 2, offset: 0 });

  fireEvent.scroll(window);
  expect(onLocationChange).toHaveBeenCalledTimes(1);

  rects.set(2, { top: -200, bottom: -100 });
  rects.set(3, { top: -100, bottom: 0 });
  fireEvent.scroll(window);
  expect(onLocationChange).toHaveBeenCalledTimes(1);

  unmount();
  rects.set(2, { top: -100, bottom: 0 });
  rects.set(3, { top: 0, bottom: 100 });
  fireEvent.scroll(window);
  expect(onLocationChange).toHaveBeenCalledTimes(1);
});
