import { cleanup, render, screen, fireEvent, act } from "@testing-library/react";
import { afterEach, it, expect, vi } from "vitest";
import { MemoryRouter } from "react-router-dom";
import { UndoDialog } from "./UndoDialog";
import { ApiError } from "../api/client";
import { previewEdits, confirmEdits, type Preview, type Intent, type Commit } from "./historyApi";

vi.mock("./historyApi", () => ({ previewEdits: vi.fn(), confirmEdits: vi.fn() }));
afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});

const plan: Preview = {
  token: "preview",
  members: [
    {
      operation: "progress_recorded",
      correction: "progress_retracted",
      target: { seq: 7, revision: 4, work_id: "one", edition_id: "edition" },
      unit: "chapter",
      current: { value: "142" },
      restore: { value: "42" },
    },
  ],
};
function show(intent: Intent = { seq: 7 }) {
  const saved = vi.fn();
  const wrapper = render(
    <MemoryRouter>
      <UndoDialog intent={intent} onClose={() => wrapper.unmount()} onSaved={saved} />
    </MemoryRouter>,
  );
  return saved;
}
it("ignores late preview after closing", async () => {
  let finish!: (p: Preview) => void;
  vi.mocked(previewEdits).mockImplementation(
    () =>
      new Promise((ok) => {
        finish = ok;
      }),
  );
  show();
  fireEvent.keyDown(document, { key: "Escape" });
  expect(vi.mocked(previewEdits).mock.calls[0][1].aborted).toBe(true);
  await act(async () => finish(plan));
  expect(screen.queryByRole("dialog")).toBeNull();
  expect(confirmEdits).not.toHaveBeenCalled();
});
it("keeps a single undo separate and retries only the exact unknown request", async () => {
  vi.mocked(previewEdits).mockResolvedValue(plan);
  let reject!: (reason: unknown) => void;
  const receipt: Commit = {
    group_id: "new",
    history_path: "/history?group_id=new",
    members: [{ seq: 8, revision: 5, reverses_seq: 7 }],
  };
  vi.mocked(confirmEdits)
    .mockImplementationOnce(
      () =>
        new Promise((_, no) => {
          reject = no;
        }),
    )
    .mockResolvedValue(receipt);
  const saved = show();
  const yes = await screen.findByText("Подтвердить отмену записи");
  expect(screen.queryByText(/отмену группы/)).toBeNull();
  fireEvent.click(yes);
  fireEvent.click(yes);
  expect(confirmEdits).toHaveBeenCalledTimes(1);
  await act(async () => reject(new ApiError("internal_error", 0, "offline", true)));
  expect(saved).not.toHaveBeenCalled();
  expect(screen.getByRole("alert").textContent).toContain("могла сохраниться");
  await act(async () => {
    fireEvent.click(screen.getByText("Повторить тот же запрос"));
  });
  const calls = vi.mocked(confirmEdits).mock.calls;
  expect(calls[1]).toEqual(calls[0]);
  expect(calls[1][0]).toEqual({ seq: 7 });
  expect(saved).toHaveBeenCalledWith(receipt);
});
it("requires a new preview after another client writes", async () => {
  vi.mocked(previewEdits)
    .mockResolvedValueOnce(plan)
    .mockRejectedValueOnce(new ApiError("conflict", 409, "stale", false, "stale"));
  vi.mocked(confirmEdits).mockRejectedValue(new ApiError("conflict", 409, "stale", false, "stale"));
  const saved = show({ group_id: "one" });
  fireEvent.click(await screen.findByText("Подтвердить отмену группы"));
  expect((await screen.findByRole("alert")).textContent).toContain("Данные изменились");
  expect(screen.queryByText("Подтвердить отмену группы")).toBeNull();
  await act(async () => {
    fireEvent.click(screen.getByText("Проверить заново"));
  });
  expect(previewEdits).toHaveBeenCalledTimes(2);
  expect(confirmEdits).toHaveBeenCalledTimes(1);
  expect(saved).not.toHaveBeenCalled();
});
it("explains uncertain external results without accepting a partial group", async () => {
  vi.mocked(previewEdits).mockResolvedValue({
    members: [],
    independent: [7],
    blocked: [{ operation: "watch_changed", seq: 8, reason: "uncertain" }],
  });
  show({ group_id: "mixed" });
  expect(await screen.findByText(/Результат внешнего/)).toBeTruthy();
  expect(screen.getByText(/отдельно.*№7/)).toBeTruthy();
  expect(screen.queryByText("Подтвердить отмену группы")).toBeNull();
});
