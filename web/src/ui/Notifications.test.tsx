import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { Notifications, useNotify } from "./Notifications";

function Actions() {
  const notify = useNotify();
  return (
    <>
      <button onClick={() => notify({ tone: "success", message: "Saved" })}>Save</button>
      <button onClick={() => notify({ tone: "error", message: "Failed" })}>Fail</button>
    </>
  );
}

afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

it("expires individual confirmations and lets the user dismiss an error", () => {
  vi.useFakeTimers();
  render(<Notifications><Actions /></Notifications>);
  fireEvent.click(screen.getByText("Fail"));
  fireEvent.click(screen.getByText("Save"));
  act(() => vi.advanceTimersByTime(3000));
  fireEvent.click(screen.getByText("Save"));
  expect(screen.getAllByRole("status")).toHaveLength(2);
  act(() => vi.advanceTimersByTime(2000));
  expect(screen.getAllByRole("status")).toHaveLength(1);
  act(() => vi.advanceTimersByTime(3000));
  expect(screen.queryByRole("status")).toBeNull();
  expect(screen.getByRole("alert").textContent).toContain("Failed");
  fireEvent.click(screen.getByRole("button", { name: "Dismiss notification" }));
  expect(screen.queryByRole("alert")).toBeNull();
});
