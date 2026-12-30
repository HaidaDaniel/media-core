import { cleanup, render, screen, fireEvent } from "@testing-library/react";
import { afterEach, it, expect, vi } from "vitest";
import { MemoryRouter } from "react-router-dom";
import { BatchEdit } from "./BatchEdit";
afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});
it("submits one base revision for both changes and preserves the API conflict reason", async () => {
  const fetch = vi
    .fn()
    .mockResolvedValue(
      new Response(
        JSON.stringify({
          ok: false,
          error: { code: "conflict", message: "error", details: { reason: "unchanged_member" } },
        }),
        { status: 409 },
      ),
    );
  vi.stubGlobal("fetch", fetch);
  const refresh = vi.fn();
  render(
    <MemoryRouter>
      <BatchEdit revision={5} edition="one" busy={false} refresh={refresh} />
    </MemoryRouter>,
  );
  fireEvent.click(screen.getByText("Глава и оценка вместе"));
  fireEvent.change(screen.getByLabelText("Номер главы"), { target: { value: "142" } });
  fireEvent.change(screen.getByLabelText("Оценка от 1 до 10"), { target: { value: "8" } });
  fireEvent.click(screen.getByText("Проверить изменения"));
  expect((await screen.findByRole("alert")).textContent).toContain("уже сохранено");
  expect(fetch).toHaveBeenCalledTimes(1);
  expect(JSON.parse(fetch.mock.calls[0][1].body)).toEqual({
    edits: [
      {
        edition_id: "one",
        base_revision: 5,
        operation: "progress_recorded",
        unit: "chapter",
        position: "142",
      },
      { edition_id: "one", base_revision: 5, operation: "rating_set", rating: 8 },
    ],
  });
  expect(refresh).not.toHaveBeenCalled();
});
