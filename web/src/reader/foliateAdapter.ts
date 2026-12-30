// Trial only. The application does not import this module.
import { createElement, useEffect, useRef, useState } from "react";
import { plainRenderer } from "./PlainRenderer";
import {
  normalizeReaderLocation, splitReaderParagraphs,
  type ReaderLocation, type ReaderRenderer, type RendererProps, type VerifiedSection,
} from "./renderer";

type Flow = "paginated" | "scrolled";

export function sectionBook(section: VerifiedSection, vertical: boolean) {
  const { editionId, provider, sourceId, revision, chapter, sourceSha256, text } = section;
  const id = JSON.stringify([editionId, provider, sourceId, revision, chapter, sourceSha256]);
  let active = false;
  // The host owns neighbor fetches. A blank local document avoids blob
  // URLs and never parses even one character of the book as markup.
  const item = {
    id,
    load() { active = true; return "about:blank"; },
    unload() { active = false; },
  };
  return {
    dir: vertical ? "rtl" as const : "ltr" as const,
    sections: [item],
    fill(doc: Document) {
      if (!active) return;
      const fragment = doc.createDocumentFragment();
      splitReaderParagraphs(text).forEach((line, index) => {
        const p = doc.createElement("p");
        p.dataset.paragraphIndex = String(index);
        p.append(doc.createTextNode(line));
        p.style.whiteSpace = "pre-wrap";
        p.style.minBlockSize = "1em";
        fragment.append(p);
      });
      doc.body.style.writingMode = vertical ? "vertical-rl" : "horizontal-tb";
      doc.body.replaceChildren(fragment);
    },
  };
}

export function locationRange(doc: Document, text: string, start: ReaderLocation): Range {
  const { paragraph, offset } = normalizeReaderLocation(text, start);
  const line = doc.querySelector(`[data-paragraph-index="${paragraph}"]`)?.firstChild;
  if (!line) throw new Error("Missing paragraph");
  const range = doc.createRange();
  range.setStart(line, Array.from(line.textContent ?? "").slice(0, offset).join("").length);
  range.collapse(true);
  return range;
}

export function rangeLocation(range: Range): ReaderLocation | undefined {
  const node = range.startContainer;
  const index = node.parentElement?.dataset.paragraphIndex;
  if (node.nodeType !== 3 || index === undefined) return;
  const value = node.textContent ?? "";
  return { paragraph: Number(index), offset: Array.from(value.slice(0, range.startOffset)).length };
}

type TrialProps = RendererProps & { flow: Flow; vertical: boolean };
const beginning = { paragraph: 0, offset: 0 };

function Trial({ flow, vertical, ...props }: TrialProps) {
  const { section, settings } = props;
  const root = useRef<HTMLDivElement>(null);
  const latest = useRef(props);
  latest.current = props;
  const [failure, setFailure] = useState("");
  const { editionId, provider, sourceId, revision, chapter, sourceSha256, text } = section;

  useEffect(() => {
    const host = root.current;
    if (!host || failure) return;
    const abort = new AbortController();
    const { signal } = abort;
    const book = sectionBook(section, vertical);
    let stop: (() => void) | undefined;
    // The pinned module schedules a background read in requestAnimationFrame
    // on load. It must finish before destroy() drops its private view.
    let frame = 0;
    const refuse = (reason: string) => {
      if (signal.aborted || frame) return;
      frame = requestAnimationFrame(() => {
        frame = requestAnimationFrame(() => {
          if (!signal.aborted) setFailure(reason);
        });
      });
    };
    const run = async () => {
      const { Paginator } = await import("foliate-js/paginator.js");
      if (signal.aborted) return;
      document.addEventListener("securitypolicyviolation", event => {
        if (/^(style-src|frame-src)/.test(event.effectiveDirective)) refuse("policy");
      }, { signal });
      const view = new Paginator();
      view.style.display = "block";
      view.style.height = "75vh";
      view.setAttribute("flow", flow);
      view.open(book);
      host.append(view);
      stop = () => {
        if (view.getContents().length) view.destroy();
        view.remove();
        book.sections[0].unload();
      };
      const start = latest.current.location ?? beginning;
      let loaded = false;
      view.addEventListener("load", event => {
        const doc = (event as CustomEvent<{ doc: Document }>).detail.doc;
        if (!doc?.body) { refuse("document"); return; }
        book.fill(doc);
        const dark = settings.theme === "dark";
        Object.assign(doc.body.style, {
          lineHeight: String(settings.spacing), fontSize: settings.size + "rem",
          color: dark ? "#eee" : "#171717", background: dark ? "#171717" : "#fff",
          maxInlineSize: settings.width + "rem",
        });
        loaded = true;
      }, { signal });
      view.addEventListener("relocate", event => {
        const { reason, range } = (event as CustomEvent<{ reason: string; range?: Range }>).detail;
        if (!loaded || !range || !["page", "scroll", "snap"].includes(reason)) return;
        const location = rangeLocation(range);
        if (location) latest.current.onLocationChange?.(location);
      }, { signal });
      await view.goTo({ index: 0, anchor: doc => locationRange(doc, text, start) });
      if (signal.aborted) return;
      if (!loaded) { refuse("load"); return; }
      host.dataset.loaded = "true";
    };
    const timer = window.setTimeout(() => {
      if (!host.dataset.loaded) refuse("timeout");
    }, 3000);
    void run().catch(() => refuse("layout"));
    return () => {
      abort.abort();
      cancelAnimationFrame(frame);
      clearTimeout(timer);
      delete host.dataset.loaded;
      stop?.();
    };
  }, [failure, flow, vertical, editionId, provider, sourceId, revision, chapter, sourceSha256, text,
    settings.size, settings.theme, settings.spacing, settings.width]);

  return failure
    ? createElement("div", { "data-fallback": failure }, createElement(plainRenderer.Component, props))
    : createElement("div", { ref: root, "data-trial": flow });
}

export function foliateTrial(flow: Flow, vertical = false): ReaderRenderer {
  return {
    id: "foliate-" + flow,
    label: "Foliate trial",
    Component: props => createElement(Trial, { ...props, flow, vertical }),
  };
}
