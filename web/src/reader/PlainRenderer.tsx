import { Button } from "../ui";
import { useEffect, useMemo, useRef, useState } from "react";
import {
  normalizeReaderLocation,
  readerLocationsEqual,
  splitReaderParagraphs,
  type ReaderLocation,
  type ReaderRenderer,
  type RendererProps,
} from "./renderer";

// Locate the first visible line without walking every character of a
// long paragraph. DOM ranges address UTF-16 units. The saved offset counts
// Unicode code points so it survives a different viewport and font.
function visibleOffset(element: HTMLElement): number {
  const node = element.firstChild;
  if (!(node instanceof Text) || !node.length || typeof Range.prototype.getBoundingClientRect !== "function") return 0;
  const range = document.createRange();
  let low = 0, high = node.length;
  while (low < high) {
    const middle = (low + high) >>> 1;
    range.setStart(node, middle);
    range.setEnd(node, middle + 1);
    if (range.getBoundingClientRect().bottom <= 32) low = middle + 1;
    else high = middle;
  }
  if (low && /[\uDC00-\uDFFF]/.test(node.data.charAt(low))) low--;
  return Array.from(node.data.slice(0, low)).length;
}

function restore(element: HTMLElement, offset: number) {
  const node = element.firstChild;
  if (!(node instanceof Text) || !node.length || typeof Range.prototype.getBoundingClientRect !== "function") {
    element.scrollIntoView?.({block:"start"});
    return;
  }
  const start = Math.min(node.length - 1, Array.from(node.data).slice(0,offset).join("").length);
  const range = document.createRange();
  range.setStart(node, start);
  range.setEnd(node, start + 1);
  window.scrollBy(0, range.getBoundingClientRect().top - 66);
}

function visibleLocation(nodes: NodeListOf<HTMLElement>): ReaderLocation | undefined {
  const viewportHeight = window.innerHeight || document.documentElement.clientHeight || 0;
  // Plain paragraphs are in document order. Find the first visible line
  // without measuring every preceding paragraph on every scroll event.
  let start = 0, end = nodes.length;
  while (start < end) {
    const middle = Math.floor((start + end) / 2);
    if (nodes[middle].getBoundingClientRect().bottom <= 32) start = middle + 1;
    else end = middle;
  }
  for (let index = start; index < nodes.length; index++) {
    const rect = nodes[index].getBoundingClientRect();
    if (rect.top >= viewportHeight) break;
    if (rect.bottom > rect.top && rect.bottom > 32) return { paragraph: index, offset: visibleOffset(nodes[index]) };
  }
}

/**
 * The safe paragraph fallback renderer. Every newline-delimited paragraph,
 * including an empty line, has a stable index; chapter text is rendered as
 * React text nodes so ruby-like markup, scripts and HTML stay literal.
 */
function ScrollText({ section, settings, location, onLocationChange }: RendererProps) {
  const paragraphs = useMemo(() => splitReaderParagraphs(section.text).map((line, index) =>
    <p key={index} data-paragraph-index={index}>{line}</p>), [section.text]);
  const article = useRef<HTMLElement>(null);
  const callback = useRef(onLocationChange);
  callback.current = onLocationChange;

  useEffect(() => {
    const root = article.current;
    if (!root) return;
    const initial = location === undefined ? undefined : normalizeReaderLocation(section.text, location);
    const nodes = root.querySelectorAll<HTMLElement>("[data-paragraph-index]");
    if (initial && nodes[initial.paragraph]) restore(nodes[initial.paragraph], initial.offset);
    // The restored character can be midway along the first visible line.
    // Treat the viewport after mounting as the baseline, not reader input.
    let last = visibleLocation(nodes) ?? initial;
    let disposed = false;
    const report = () => {
      if (disposed) return;
      const next = visibleLocation(nodes);
      if (!next || readerLocationsEqual(last, next)) return;
      last = next;
      // Resizing a side-by-side comparison can reflow the hidden chapter.
      if (!document.querySelector(".reader-compare[open]")) callback.current?.(next);
    };
    window.addEventListener("scroll", report, { passive: true });
    window.addEventListener("resize", report);
    return () => {
      disposed = true;
      window.removeEventListener("scroll", report);
      window.removeEventListener("resize", report);
    };
    // A mounted section owns its listeners; a new section or chapter remounts.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [section.editionId, section.provider, section.sourceId, section.revision, section.chapter, section.sourceSha256, section.text]);

  return <article ref={article} aria-label={section.translationLanguage ? "Published translation" : "Original text"} lang={section.translationLanguage} data-renderer="plain" data-theme={settings.theme}>
    {paragraphs}
  </article>;
}

const flowKey = "media-core.reader.flow.v1";
type PageModule = typeof import("./PagedText");

function wantsPages() {
  try { return localStorage.getItem(flowKey) === "pages"; }
  catch { return false; }
}

export function PlainRenderer(props: RendererProps) {
  const [paged, setPaged] = useState(wantsPages);
  const [module, setModule] = useState<PageModule>();
  const [failed, setFailed] = useState(false);
  const [temporary, setTemporary] = useState(false);
  function switchMode(pages: boolean, fallback = false) {
    setPaged(pages);
    setFailed(fallback);
    try {
      localStorage.setItem(flowKey, pages ? "pages" : "scroll");
      setTemporary(false);
    } catch { setTemporary(true); }
  }

  useEffect(() => {
    if (!paged || module) return;
    let current = true;
    import("./PagedText").then(value => {
      if (current) setModule(value);
    }, () => {
      if (current) switchMode(false, true);
    });
    return () => { current = false; };
  }, [paged, module]);

  const Pages = module?.PagedText;
  return <>
    {temporary && <p>Режим действует только в этой вкладке.</p>}
    {failed && <p role="alert">Страницы недоступны. Оставлена прокрутка.</p>}
    {paged && Pages ? <Pages {...props} scroll={() => switchMode(false)} fallback={() => switchMode(false, true)} /> :
      <div>
        <div className="reader-mode">
          <Button size="sm" onClick={() => switchMode(!paged)}>{paged ? "Отменить загрузку" : "Страницы"}</Button>
        </div>
        <ScrollText {...props} />
      </div>}
  </>;
}

export const plainRenderer: ReaderRenderer = {
  id: "plain",
  label: "Plain text",
  Component: PlainRenderer,
};
