import {
  cleanup,
  render,
  screen,
  fireEvent,
  within,
  waitFor,
} from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { MemoryRouter } from "react-router-dom";
import { ApiError } from "../api/client";
import { HistoryPage } from "./HistoryPage";
import { BatchEdit } from "./BatchEdit";
import {
  listProposals,
  decideProposal,
  proposeEdits,
  confirmEdits,
  previewEdits,
  type Proposal,
} from "./historyApi";
vi.mock("./historyApi", () => ({
  listProposals: vi.fn(),
  decideProposal: vi.fn(),
  proposeEdits: vi.fn(),
  previewEdits: vi.fn(),
  confirmEdits: vi.fn(),
}));
afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});
const p: Proposal = {
  seq: 7,
  profile: "assistant",
  proposer: "mcp_client/abcd",
  version: "reviewed",
  created_at: 1234,
  expires_at: 1234 + 86400,
  status: "pending",
  plan: {
    members: [
      {
        operation: "progress_recorded",
        correction: "progress_recorded",
        unit: "chapter",
        target: { seq: 0, work_id: "one", edition_id: "two", revision: 4 },
        current: { value: "42" },
        restore: { value: "145" },
      },
    ],
  },
};
function open() {
  vi.mocked(listProposals).mockResolvedValue({ items: [p] });
  render(
    <MemoryRouter initialEntries={["/history?proposals"]}>
      <HistoryPage />
    </MemoryRouter>,
  );
}
it("separates optional proposals and retries the original request after a lost reply", async () => {
  vi.mocked(previewEdits).mockResolvedValue({ ...p.plan, token: "token" });
  vi.mocked(proposeEdits)
    .mockRejectedValueOnce(new Error("connection lost"))
    .mockResolvedValue(p);
  const refresh = vi.fn();
  render(
    <MemoryRouter>
      <BatchEdit revision={4} edition="two" busy={false} refresh={refresh} />
    </MemoryRouter>,
  );
  fireEvent.click(screen.getByText("Глава и оценка вместе"));
  fireEvent.change(screen.getByLabelText("Номер главы"), {
    target: { value: "145" },
  });
  fireEvent.change(screen.getByLabelText("Оценка от 1 до 10"), {
    target: { value: "8" },
  });
  fireEvent.click(screen.getByText("Проверить изменения"));
  fireEvent.click(await screen.findByText("Предложить без сохранения"));
  fireEvent.click(await screen.findByText("Повторить тот же запрос"));
  expect(
    (await screen.findByText("Проверить статус")).getAttribute("href"),
  ).toBe("/history?proposals");
  expect(vi.mocked(proposeEdits).mock.calls[0]).toEqual(
    vi.mocked(proposeEdits).mock.calls[1],
  );
  expect(confirmEdits).not.toHaveBeenCalled();
  expect(refresh).not.toHaveBeenCalled();
});
it("shows the proposer and diff, cancels via Escape, reloads a concurrent rejection", async () => {
  open();
  await screen.findByText(/Предложил MCP · abcd/);
  expect(screen.getByText(/Глава 145/)).toBeTruthy();
  fireEvent.click(screen.getByText("Отклонить"));
  fireEvent.keyDown(document, { key: "Escape" });
  expect(screen.queryByRole("dialog")).toBeNull();
  expect(decideProposal).not.toHaveBeenCalled();
  fireEvent.click(screen.getByText("Принять"));
  vi.mocked(listProposals).mockResolvedValue({
    items: [{ ...p, status: "rejected" }],
  });
  vi.mocked(decideProposal).mockRejectedValue(
    new ApiError("conflict", 409, "changed", false),
  );
  fireEvent.click(
    within(screen.getByRole("dialog")).getByText("Подтвердить правки"),
  );
  await screen.findByText(/№7 · Отклонено/);
  expect(screen.queryByText("Принять")).toBeNull();
  expect(decideProposal).toHaveBeenCalledTimes(1);
});
it("filters by status, confirms rejection and shows only applied undo links", async () => {
  open();
  fireEvent.click(await screen.findByText("Отклонить"));
  vi.mocked(listProposals).mockResolvedValue({ items: [] });
  vi.mocked(decideProposal).mockResolvedValue({ ...p, status: "rejected" });
  fireEvent.click(screen.getByText("Подтвердить отказ"));
  await screen.findByText(/№7 · Отклонено/);
  expect(decideProposal).toHaveBeenCalledWith(p, "reject");
  expect(screen.queryByText(/Правки и отмена/)).toBeNull();
  vi.mocked(listProposals).mockResolvedValue({
    items: [
      {
        ...p,
        status: "applied",
        receipt: {
          group_id: "group",
          members: [{ seq: 9, revision: 5, reverses_seq: 0 }],
        },
      },
    ],
  });
  fireEvent.change(screen.getByLabelText("Статус предложения"), {
    target: { value: "applied" },
  });
  await waitFor(() =>
    expect(screen.getByText(/Правки и отмена/).getAttribute("href")).toBe(
      "/history?group_id=group",
    ),
  );
  expect(vi.mocked(listProposals).mock.lastCall?.[0]).toBe("applied");
});
