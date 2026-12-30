import {
  cleanup,
  render,
  screen,
  fireEvent,
  waitFor,
  act,
} from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { Link, MemoryRouter, useNavigate } from "react-router-dom";
import { ApiError } from "../api/client";
import { HistoryPage } from "./HistoryPage";
import {
  type Change,
  type HistoryList,
  getChange,
  listChanges,
} from "./historyApi";

vi.mock("./historyApi", () => ({ getAccess: vi.fn(async () => ({ paused: false, locked: false })), listChanges: vi.fn(), getChange: vi.fn() }));
afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});
const row: Change = {
  seq: 7,
  group_id: "GROUP",
  recorded_at: "2026-01-02T00:00:00Z",
  channel: "web",
  actor: "shared_owner",
  origin: "command",
  operation: "progress_recorded",
  before: { value: "chapter 42" },
  after: { value: "chapter 142" },
  before_known: true,
  outcome: "applied",
  work_id: "first",
  edition_id: "ed",
  archived: true,
  undo: "unavailable",
};
const data = (items: Change[], next_cursor?: string): HistoryList => ({
  items,
  coverage_since: row.recorded_at,
  next_cursor,
});
function NavigateTest() {
  const go = useNavigate();
  return (
    <>
      <Link to="/history?work_id=second">Другая книга</Link>
      <button onClick={() => go(-1)}>Назад</button>
      <HistoryPage />
    </>
  );
}
function open() {
  render(
    <MemoryRouter initialEntries={["/history?work_id=first"]}>
      <NavigateTest />
    </MemoryRouter>,
  );
}

describe("История изменений", () => {
  it("drops a delayed page on work switch even when the transport ignores abort", async () => {
    let finish!: (page: HistoryList) => void;
    vi.mocked(listChanges)
      .mockResolvedValueOnce(data([row], "older"))
      .mockImplementationOnce(
        () =>
          new Promise((done) => {
            finish = done;
          }),
      )
      .mockResolvedValueOnce(
        data([
          {
            ...row,
            seq: 10,
            operation: "archived",
            work_id: "second",
            before: {},
            after: {},
          },
        ]),
      );
    open();
    expect(await screen.findByText("гл. 42 → гл. 142")).toBeTruthy();
    fireEvent.click(screen.getByText("Показать ещё"));
    const [, cursor, signal] = vi.mocked(listChanges).mock.calls[1];
    expect(cursor).toBe("older");
    fireEvent.click(screen.getByText("Другая книга"));
    expect(await screen.findByText("Перенос в архив")).toBeTruthy();
    expect(signal.aborted).toBe(true);
    await act(async () => finish(data([{ ...row, seq: 6 }])));
    expect(screen.queryByText(/гл. 142/)).toBeNull();
    expect(screen.getByText("В архиве")).toBeTruthy();
    expect(getChange).not.toHaveBeenCalled();
  });
  it("loads text only on expansion and never evaluates markup", async () => {
    const title = "<script>test</script>" + "長い日本語の題名".repeat(29);
    vi.mocked(listChanges).mockResolvedValue(
      data([
        {
          ...row,
          operation: "watch_changed",
          action: "pause",
          stage: "pending",
          outcome: "uncertain",
        },
      ]),
    );
    vi.mocked(getChange).mockResolvedValue({
      change: row,
      titles: [
        {
          target: "work",
          id: "title",
          before: "active",
          after: "preferred",
          text: title,
        },
      ],
      truncated: true,
    });
    open();
    expect(await screen.findByText("Ожидает ответа")).toBeTruthy();
    expect(screen.getByText("Release Watcher · пауза")).toBeTruthy();
    expect(getChange).not.toHaveBeenCalled();
    const button = screen.getByRole("button", { name: /Подробности/ });
    fireEvent.click(button);
    expect(await screen.findByText(title)).toBeTruthy();
    expect(document.querySelector("script")).toBeNull();
    expect(button.getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByText(/Часть названий/)).toBeTruthy();
    expect(screen.getByText(/Отмена недоступна/)).toBeTruthy();
    expect(screen.getByText("История издания").getAttribute("href")).toBe(
      "/history?edition_id=ed",
    );
    fireEvent.click(button);
    expect(vi.mocked(getChange).mock.calls[0][1].aborted).toBe(true);
  });
  it("keeps filters in the URL across navigation", async () => {
    vi.mocked(listChanges).mockResolvedValue(data([]));
    open();
    expect(await screen.findByText(/Изменений по этим/)).toBeTruthy();
    fireEvent.click(screen.getByText("Фильтры"));
    fireEvent.change(screen.getByLabelText("Канал"), {
      target: { value: "mcp_http" },
    });
    fireEvent.click(screen.getByText("Применить"));
    await waitFor(() =>
      expect(vi.mocked(listChanges).mock.calls.at(-1)?.[0]).toBe(
        "work_id=first&channel=mcp_http",
      ),
    );
    fireEvent.click(screen.getByText("Другая книга"));
    fireEvent.click(screen.getByText("Назад"));
    await waitFor(() =>
      expect(vi.mocked(listChanges).mock.calls.at(-1)?.[0]).toBe(
        "work_id=first&channel=mcp_http",
      ),
    );
  });
  it("offers retry and preserves the path when login expires", async () => {
    vi.mocked(listChanges)
      .mockRejectedValueOnce(new Error("offline"))
      .mockRejectedValueOnce(
        new ApiError("unauthorized", 401, "expired", false),
      );
    open();
    fireEvent.click(await screen.findByText("Повторить"));
    expect(await screen.findByText("Войти снова")).toBeTruthy();
  });
});
