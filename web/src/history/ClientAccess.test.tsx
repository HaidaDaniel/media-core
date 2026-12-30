import {
  cleanup,
  render,
  screen,
  fireEvent,
  waitFor,
  within,
} from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { MemoryRouter } from "react-router-dom";
import { ApiError } from "../api/client";
import { ClientAccess } from "./ClientAccess";
import {
  getAccess,
  previewAccess,
  confirmAccess,
  type AccessStatus,
} from "./historyApi";

vi.mock("./historyApi", () => ({
  getAccess: vi.fn(),
  previewAccess: vi.fn(),
  confirmAccess: vi.fn(),
}));
afterEach(() => {
  cleanup();
  vi.resetAllMocks();
});
const initial: AccessStatus = {
  profile: "full",
  actor: "shared_owner",
  paused: false,
  locked: false,
  revision: 1,
  work_id: "book",
};
function openAccess(work?: string) {
  vi.mocked(previewAccess).mockImplementation(async (change) => ({
    change,
    token: "hidden-preview",
    actor: "shared_owner",
    expires: 9999999999,
    revision: 1,
  }));
  render(
    <MemoryRouter>
      <ClientAccess work={work} title="Звёзды" />
    </MemoryRouter>,
  );
}
it("requires separate approval and refreshes lock status", async () => {
  vi.mocked(getAccess).mockResolvedValue(initial);
  openAccess("book");
  fireEvent.click(await screen.findByText(/MCP · Запись разрешена/));
  fireEvent.click(screen.getByText("Запретить правки через MCP"));
  const dialog = await screen.findByRole("dialog");
  expect(within(dialog).getByText(/Звёзды · book/)).toBeTruthy();
  expect(confirmAccess).not.toHaveBeenCalled();
  expect(screen.queryByText("hidden-preview")).toBeNull();
  vi.mocked(getAccess).mockResolvedValue({
    ...initial,
    locked: true,
    revision: 2,
  });
  fireEvent.click(within(dialog).getByText("Подтвердить"));
  await screen.findByText(/MCP · Правки запрещены/);
  expect(confirmAccess).toHaveBeenCalledTimes(1);
});
it("recovers from a stale profile decision without auto-retry", async () => {
  vi.mocked(getAccess).mockResolvedValue({
    ...initial,
    clients: [{ id: "client", profile: "full" }],
  });
  vi.mocked(confirmAccess).mockRejectedValue(
    new ApiError("conflict", 409, "stale", false),
  );
  openAccess();
  fireEvent.click(await screen.findByText(/MCP · Запись разрешена/));
  fireEvent.change(screen.getByLabelText("Подключение"), {
    target: { value: "client" },
  });
  fireEvent.click(screen.getByText("Изменить профиль"));
  fireEvent.click(await screen.findByText("Подтвердить"));
  await screen.findByText(/Настройки изменились/);
  expect(confirmAccess).toHaveBeenCalledTimes(1);
  expect(screen.queryByRole("dialog")).toBeNull();
});
it("supports owner recovery and cancel", async () => {
  vi.mocked(getAccess).mockResolvedValue({ ...initial, paused: true });
  openAccess();
  fireEvent.click(await screen.findByText(/Запись приостановлена/));
  fireEvent.click(screen.getByText("Возобновить запись через MCP"));
  const dialog = await screen.findByRole("dialog");
  fireEvent.click(within(dialog).getByText("Отмена"));
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  expect(confirmAccess).not.toHaveBeenCalled();
});
