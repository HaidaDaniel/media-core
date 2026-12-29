import { useEffect, useRef } from "react";
import {
  normalizeReaderLocation,
  readerLocationsEqual,
  splitReaderParagraphs,
  type ReaderLocation,
  type ReaderRenderer,
  type RendererProps,
} from "./renderer";

function visibleLocation(article: HTMLElement, text: string): ReaderLocation {
  const nodes = article.querySelectorAll<HTMLElement>("[data-paragraph-index]");
  if (nodes.length === 0) return { paragraph: 0, offset: 0 };
  const viewportHeight = window.innerHeight || document.documentElement.clientHeight || 0;
  let lastVisible = 0;
  for (const node of nodes) {
    const rect = node.getBoundingClientRect();
    if (rect.bottom <= 0) continue;
    const index = Number(node.dataset.paragraphIndex ?? 0);
    lastVisible = index;
    if (rect.top < Math.max(viewportHeight, 1)) return normalizeReaderLocation(text, { paragraph: index, offset: 0 });
  }
  return normalizeReaderLocation(text, { paragraph: lastVisible, offset: 0 });
}

/**
 * The safe paragraph fallback renderer. Every newline-delimited paragraph,
 * including an empty line, has a stable index; chapter text is rendered as
 * React text nodes so ruby-like markup, scripts and HTML stay literal.
 */
export function PlainRenderer({ section, settings, location, onLocationChange }: RendererProps) {
  const paragraphs = splitReaderParagraphs(section.text);
  const article = useRef<HTMLElement>(null);
  const callback = useRef(onLocationChange);
  callback.current = onLocationChange;

  useEffect(() => {
    const root = article.current;
    if (!root) return;
    const initial = location === undefined ? undefined : normalizeReaderLocation(section.text, location);
    let last = initial ?? visibleLocation(root, section.text);
    if (initial !== undefined && initial.paragraph > 0) {
      root.querySelector<HTMLElement>(`[data-paragraph-index="${initial.paragraph}"]`)?.scrollIntoView?.({ block: "start" });
    }
    let disposed = false;
    const report = () => {
      if (disposed) return;
      const next = visibleLocation(root, section.text);
      if (readerLocationsEqual(last, next)) return;
      last = next;
      callback.current?.(next);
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

  return <article ref={article} aria-label="Original text" data-renderer="plain" data-theme={settings.theme}>
    {paragraphs.map((line, index) => <p key={index} data-paragraph-index={index}>{line}</p>)}
  </article>;
}

export const plainRenderer: ReaderRenderer = {
  id: "plain",
  label: "Plain text",
  Component: PlainRenderer,
};
