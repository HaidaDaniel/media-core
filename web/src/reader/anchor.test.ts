import { expect, it } from "vitest";
import { resumeLocation, type ReadingStatus } from "./anchor";

const pin = {
  provider:"local", source_id:"work", content_revision:"a".repeat(64),
  chapter:2, chapter_key:"second", text_sha256:"b".repeat(64),
};
const at = { paragraph:1, offset:2 };
const status: ReadingStatus = {
  revision:4, edition_revision:3, completed:0, relocation_required:false, anchor:{...pin,...at},
};
const text = "文\r\n🙂ю";
it("resumes only the exact verified paragraph and code point", () => {
  expect(resumeLocation(pin,status,text)).toEqual(at);
  for (const other of [
    {chapter_key:"one"},{text_sha256:"c".repeat(64)},{source_id:"other"},
    {provider:"other"},{chapter:1},{content_revision:"b".repeat(64)},
    {paragraph:2},{offset:3},{offset:-1},{selection:3},
  ]) {
    expect(resumeLocation(pin,{...status,anchor:{...pin,...at,...other}},text)).toBeUndefined();
  }
  expect(resumeLocation(pin,{...status,relocation_required:true},text)).toBeUndefined();
});
