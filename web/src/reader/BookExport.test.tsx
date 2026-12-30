import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { setCSRFToken } from "../api/client";
import { BookExport } from "./BookExport";

const source = { edition_id:"edition", source:{provider:"local",id:"book"}, revision:"v1", total:200 };
const plan = { token:"preview", expires:4_000_000_000, max_bytes:8388608, title:"本",
  chapters:[{key:"k",label:"One"}], omitted:[] };

afterEach(() => {
  cleanup();
  setCSRFToken(null);
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

async function start() {
  const fetch = vi.fn().mockResolvedValueOnce({ ok:true, json:async () => ({ok:true, data:plan}) });
  vi.stubGlobal("fetch", fetch);
  setCSRFToken("test");
  render(<BookExport current={source} />);
  fireEvent.click(screen.getByText("Скачать книгу"));
  const end = screen.getByLabelText("По позицию");
  fireEvent.change(end, { target:{value:"129"} });
  const preview = screen.getByText("Проверить состав") as HTMLButtonElement;
  expect(preview.disabled).toBe(true);
  fireEvent.change(end, { target:{value:"1"} });
  fireEvent.click(preview);
  fireEvent.click(await screen.findByLabelText("Подтверждаю право на выгрузку"));
  return fetch;
}

it("aborts a pending download without reporting success", async () => {
  const fetch = await start();
  let resolve!: (value: Response) => void;
  fetch.mockReturnValueOnce(new Promise<Response>(r => {resolve=r;}));
  fireEvent.click(screen.getByText("Скачать EPUB"));
  fireEvent.click(screen.getByText("Отменить"));
  expect(fetch.mock.calls[1][1].signal.aborted).toBe(true);
  await act(async () => resolve(new Response("abc",{headers:{"Content-Type":"application/epub+zip","Content-Length":"3"}})));
  expect(screen.queryByText(/передан браузеру/)).toBeNull();
  expect(screen.queryByRole("alert")).toBeNull();
});

it.each([409, 200])("rejects stale plans or truncated bytes (HTTP %s)", async status => {
  const fetch = await start();
  fetch.mockResolvedValueOnce(new Response("ab",{status,headers:{"Content-Type":"application/epub+zip","Content-Length":"3"}}));
  fireEvent.click(screen.getByText("Скачать EPUB"));
  expect((await screen.findByRole("alert")).textContent).toContain(status===409 ? "изменилась" : "Не удалось");
  expect(screen.queryByText(/передан браузеру/)).toBeNull();
  expect(screen.queryByText("Скачать EPUB")).toBeNull();
});

it("never silently picks the original when a translation pin is incomplete", () => {
  render(<BookExport current={{...source, translation:{status:"missing",chapter_key:"k",original_available:true}}}/>);
  expect((screen.getByText("Проверить состав") as HTMLButtonElement).disabled).toBe(true);
});
