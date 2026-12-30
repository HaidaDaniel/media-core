import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, expect, it } from "vitest";
import { Compare, sameChapter } from "./Compare";

const current = {
  edition_id:"book", source:{provider:"local",id:"source"}, chapter:2, chapter_key:"k",
  source_sha256:"a".repeat(64), revision:"r", text:"original",
};
const choice = {
  language:"ru", version_id:"version", selection:1, source_sha256:current.source_sha256,
  layer:"imported", historical:true, blob_sha256:"b".repeat(64),
};
const other = { ...current, text:"published", translation:{
  ...choice, chapter_key:"k", status:"historical" as const, original_available:true,
} };

afterEach(cleanup);

it("requires a second readable version of the same source", () => {
  const view = render(<Compare current={current} endpoint="/r" />);
  expect(screen.queryByRole("button")).toBeNull();
  view.rerender(<Compare current={{...current,publications:[{...choice,source_sha256:"old"}]}} endpoint="/r" />);
  expect(screen.queryByRole("button")).toBeNull();
});

it("matches the source, key and publication independently", () => {
  expect(sameChapter(current,other,choice)).toBe(true);
  expect(sameChapter(other,current)).toBe(true);
  for (const changed of [
    {chapter_key:"other"}, {revision:"old"}, {chapter:3}, {source_sha256:"a"}, {text:""},
    {source:{provider:"local",id:"elsewhere"}}, {edition_id:"different"},
    {translation:{...other.translation,selection:2}},
    {translation:{...other.translation,version_id:"other"}},
    {translation:{...other.translation,blob_sha256:"c".repeat(64)}},
  ]) {
    expect(sameChapter(current,{...other,...changed},choice)).toBe(false);
  }
  expect(sameChapter(current,other)).toBe(false);
});
