import { useLayoutEffect, useMemo, useRef, useState } from "react";
import { Button } from "../ui";
import { normalizeReaderLocation, splitReaderParagraphs, type ReaderLocation, type RendererProps } from "./renderer";

type Props = RendererProps & { scroll: () => void; fallback: () => void };

// Each CSS column occupies exactly one viewport width with zero gap.
// Use DOM ranges to translate the stable code-point position into this
// device's current layout. Never persist a column number.
function fragment(node: Text, index: number) {
  const range = document.createRange();
  range.setStart(node, index);
  range.setEnd(node, index + 1);
  return range.getBoundingClientRect();
}

function pageFor(book: HTMLElement, point: ReaderLocation) {
  const paragraph = book.children[point.paragraph];
  const node = paragraph.firstChild;
  const offset = node instanceof Text ? Math.min(node.length - 1,
    Array.from(node.data).slice(0, point.offset).join("").length) : -1;
  const rect = node instanceof Text && offset >= 0 ? fragment(node, offset) : paragraph.getClientRects()[0];
  return Math.floor((rect.left - book.getBoundingClientRect().left + book.scrollLeft + 0.5) /
    book.getBoundingClientRect().width);
}

function firstPoint(book: HTMLElement): ReaderLocation {
  const left = book.getBoundingClientRect().left - 0.5;
  let start = 0, end = book.children.length - 1;
  while (start < end) {
    const middle = (start + end) >>> 1;
    const rects = book.children[middle].getClientRects();
    if (rects[rects.length - 1].left < left) start = middle + 1;
    else end = middle;
  }
  const node = book.children[start].firstChild;
  if (!(node instanceof Text)) return { paragraph: start, offset: 0 };
  let low = 0, high = node.length;
  while (low < high) {
    const middle = (low + high) >>> 1;
    if (fragment(node, middle).left < left) low = middle + 1;
    else high = middle;
  }
  if (low && /[\uDC00-\uDFFF]/.test(node.data[low])) low--;
  return { paragraph: start, offset: Array.from(node.data.slice(0, low)).length };
}

export function PagedText(props: Props) {
  const { section, settings } = props;
  const root = useRef<HTMLElement>(null);
  const point = useRef(props.location ?? { paragraph: 0, offset: 0 });
  const live = useRef(props);
  live.current = props;
  const [view, setView] = useState({ page: 0, count: 1 });
  const turn = useRef((_delta: number) => {});
  const paragraphs = useMemo(() => splitReaderParagraphs(section.text).map((line, i) =>
    <p key={i} data-paragraph-index={i}>{line}</p>), [section.text]);

  useLayoutEffect(() => {
    const book = root.current!;
    let active = true;
    let page = 0, count = 1;
    const show = (next: number) => {
      page = Math.max(0, Math.min(count - 1, next));
      book.scrollLeft = Math.round(page * book.getBoundingClientRect().width);
      setView({ page, count });
    };
    function layout() {
      if (!active) return;
      try {
        const width = book.getBoundingClientRect().width;
        if (width <= 0 || !CSS.supports("column-fill", "auto") || book.scrollHeight > book.clientHeight + 1)
          throw new Error("Column layout unavailable");
        count = Math.max(1, Math.round(book.scrollWidth / width));
        show(pageFor(book, normalizeReaderLocation(section.text, point.current)));
      } catch { live.current.fallback(); }
    }
    turn.current = delta => {
      if (!active || page + delta < 0 || page + delta >= count || window.getSelection()?.toString()) return;
      try {
        show(page + delta);
        point.current = firstPoint(book);
        live.current.onLocationChange?.(point.current, "turn");
      } catch { live.current.fallback(); }
    };
    const onKey = (e: KeyboardEvent) => {
      if (document.querySelector("dialog[open]") || e.defaultPrevented || e.repeat || e.ctrlKey || e.altKey || e.metaKey || e.shiftKey ||
          (e.target instanceof Element && (e.target.closest("input,select,textarea,details,dialog,[contenteditable]") ||
            (e.target.closest("button,a") && !e.target.closest(".reader-page-controls"))))) return;
      const direction = ["ArrowRight", "PageDown"].includes(e.key) ? 1 :
        ["ArrowLeft", "PageUp"].includes(e.key) ? -1 : 0;
      if (!direction) return;
      e.preventDefault();
      turn.current(direction);
    };
    layout();
    if (typeof ResizeObserver === "undefined") { live.current.fallback(); return; }
    // Rotation can also reset the outer document scroll position. Reflow
    // anchors the column horizontally. Restore its vertical viewport after
    // the browser has finished resizing, without reporting another turn.
    let frame = 0;
    const observer = new ResizeObserver(() => {
      layout();
      cancelAnimationFrame(frame);
      frame = requestAnimationFrame(() => {
        if (!active || document.querySelector("dialog[open]")) return;
        const box = book.getBoundingClientRect();
        if (box.bottom > window.innerHeight || box.top < 0) {
          book.parentElement?.scrollIntoView({ block: "start" });
        }
      });
    });
    observer.observe(book);
    window.addEventListener("keydown", onKey, true);
    return () => {
      active = false;
      cancelAnimationFrame(frame);
      observer.disconnect();
      window.removeEventListener("keydown", onKey, true);
    };
  }, [section.text, settings.size, settings.spacing, settings.width]);

  useLayoutEffect(() => {
    root.current?.parentElement?.scrollIntoView?.({block:"start"});
  }, []);

  return <div className="reader-pages">
    <nav className="reader-page-controls" aria-label="Листание">
      <Button size="sm" onClick={props.scroll}>Прокрутка</Button>
      <span aria-live="polite">{view.page + 1} / {view.count}</span>
      <Button size="sm" aria-label="Предыдущая страница" disabled={!view.page} onClick={() => turn.current(-1)}>←</Button>
      <Button size="sm" aria-label="Следующая страница" disabled={view.page + 1 >= view.count} onClick={() => turn.current(1)}>→</Button>
    </nav>
    <article ref={root} tabIndex={0} aria-label={section.translationLanguage ? "Published translation" : "Original text"}
      lang={section.translationLanguage} data-renderer="pages" data-theme={settings.theme}>
      {paragraphs}
    </article>
  </div>;
}
