import { act, renderHook, waitFor } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import * as api from "../api/client";
import { resumeLocation, useReadingPosition, type ReadingStatus } from "./anchor";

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

it("records a page turn without scroll input and ignores layout and modal navigation", async () => {
  const get = vi.spyOn(api, "get").mockResolvedValue(status);
  const fetch = vi.spyOn(globalThis, "fetch").mockRejectedValue(new Error("offline"));
  const hook = renderHook(() => useReadingPosition("page-example", pin, text, false));
  const dialog = document.createElement("dialog");
  try {
    await waitFor(() => expect(hook.result.current.state).toBe("ready"));
    const point = { paragraph: 1, offset: 1 };
    act(() => hook.result.current.move(point));
    expect(hook.result.current.state).toBe("ready");
    dialog.open = true;
    document.body.append(dialog);
    act(() => hook.result.current.move(point, "turn"));
    expect(hook.result.current.state).toBe("ready");
    dialog.remove();
    act(() => hook.result.current.move(point, "turn"));
    expect(hook.result.current.state).toBe("pending");
  } finally {
    dialog.remove();
    hook.unmount();
    get.mockRestore();
    fetch.mockRestore();
  }
});
