import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { ReaderFrame } from "./ReaderFrame";

const key = "media-core.reader.appearance.v1";

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  localStorage.clear();
});

it.each(["{", "null", '{"size":1000,"width":-1,"spacing":"var(--a)","theme":"url(x)"}'])(
  "ignores broken or out-of-range device settings %s", value => {
    localStorage.setItem(key, value);
    const { container } = render(<ReaderFrame>Original unavailable</ReaderFrame>);
    const frame = container.querySelector("section")!;
    expect(frame.dataset.theme).toBe("dark");
    expect(frame.style.maxWidth).toBe("44rem");
    expect(frame.style.getPropertyValue("--reading-size")).toBe("1.15rem");
    expect(frame.style.getPropertyValue("--reading-spacing")).toBe("1.8");
  },
);

it("keeps settings adjustable when storage fails", () => {
  vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => { throw new Error("no storage"); });
  const { container } = render(<ReaderFrame>No chapters available</ReaderFrame>);
  fireEvent.change(screen.getByLabelText("Page theme"), { target: { value: "light" } });
  expect(container.querySelector("section")!.dataset.theme).toBe("light");
  expect(screen.getByText(/Storage unavailable/)).toBeTruthy();
  fireEvent.click(screen.getByText("Reset settings"));
  expect(container.querySelector("section")!.dataset.theme).toBe("dark");
});

it("stores only presets across books", () => {
  render(<ReaderFrame>Private book title</ReaderFrame>);
  fireEvent.change(screen.getByLabelText("Font size"), { target: { value: "1.5" } });
  expect(JSON.parse(localStorage.getItem(key)!)).toEqual({ size: 1.5, spacing: 1.8, theme: "dark", width: 44 });
});
