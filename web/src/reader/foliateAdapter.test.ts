import { afterEach, expect, it, vi } from "vitest";
import { createElement } from "react";
import { cleanup, render, waitFor } from "@testing-library/react";
import { foliateTrial, locationRange, rangeLocation, sectionBook } from "./foliateAdapter";
import type { RendererProps } from "./renderer";

const props: RendererProps = {
  section: Object.freeze({
    editionId: "edition", provider: "local", sourceId: "test", chapter: 3,
    revision: "a".repeat(64), sourceSha256: "b".repeat(64),
    text: "語😀Я\r\n\n<script>inert</script>\r終",
  }),
  settings: { theme: "dark", size: 1, width: 44, spacing: 1.8 },
};

afterEach(cleanup);

it("keeps exactly the pinned chapter, including blank lines, as literal text", () => {
  const book = sectionBook(props.section, true);
  const doc = document.implementation.createHTMLDocument();
  expect(book.sections).toHaveLength(1);
  expect(JSON.parse(book.sections[0].id)).toEqual(["edition", "local", "test", "a".repeat(64), 3, "b".repeat(64)]);
  expect(book.sections[0].load()).toBe("about:blank");
  book.fill(doc);
  expect(doc.querySelector("script")).toBeNull();
  expect(doc.body.style.writingMode).toBe("vertical-rl");
  expect(Array.from(doc.body.children, p => p.textContent)).toEqual(["語😀Я", "", "<script>inert</script>", "終"]);
  for (const [paragraph, offset] of [[0, 2], [1, 0], [2, 6]]) {
    const pos = { paragraph, offset };
    const range = locationRange(doc, props.section.text, pos);
    if (paragraph === 0) expect(range.startOffset).toBe(3);
    expect(rangeLocation(range)).toEqual(pos);
  }
  book.sections[0].unload();
  doc.body.replaceChildren();
  book.fill(doc);
  expect(doc.body.childNodes).toHaveLength(0);
});

it("cancels pending startup and drops delayed callbacks after disposal", async () => {
  let release!: () => void;
  const delayed = new Promise<void>(resolve => { release = resolve; });
  const destroyed = vi.fn();
  const changes = vi.fn();
  let view: HTMLElement | undefined;
  class Fake extends HTMLElement {
    open() { view = this; }
    goTo() { return delayed; }
    destroy = destroyed;
    getContents() { return [{}]; }
  }
  customElements.define("test-paginator", Fake);
  vi.doMock("foliate-js/paginator.js", () => ({ Paginator: Fake }));
  try {
    const trial = foliateTrial("scrolled");
    const screen = render(createElement(trial.Component, { ...props, onLocationChange: changes }));
    await waitFor(() => expect(view?.isConnected).toBe(true));
    screen.unmount();
    release();
    await delayed;
    view!.dispatchEvent(new CustomEvent("load", { detail: { doc: document } }));
    view!.dispatchEvent(new CustomEvent("relocate", { detail: { reason: "scroll" } }));
    expect(destroyed).toHaveBeenCalledOnce();
    expect(changes).not.toHaveBeenCalled();
    expect(view!.isConnected).toBe(false);
  } finally { vi.doUnmock("foliate-js/paginator.js"); }
});
