import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { MemoryRouter, Route, Routes } from "react-router-dom";
import { afterEach, expect, it, vi } from "vitest";
import { ApiError, get } from "../api/client";
import { Reader } from "./Reader";

vi.mock("../api/client", async importOriginal => ({
  ...await importOriginal<typeof import("../api/client")>(),
  get: vi.fn(),
}));

const revision = "a".repeat(64);
const chapter = {
  edition_id: "edition", source: { provider: "local", id: "book" }, revision,
  page: 1, limit: 50, total: 1, toc: [{ number: 3 }], chapter: 3, source_sha256: "b".repeat(64),
  text: "原文\r\nТекст",
};

function openReader(number = "3") {
  render(<MemoryRouter initialEntries={["/read/edition/local/book/" + revision + "/" + number]}>
    <Routes><Route path="/read/:edition/:provider/:source/:revision/:chapter" element={<Reader />} /></Routes>
  </MemoryRouter>);
}

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

it("holds an unsupported alias without sending a request", () => {
  openReader("1.5");
  expect(screen.getByRole("alert").textContent).toContain("Invalid");
  expect(get).not.toHaveBeenCalled();
});

it("distinguishes empty content from text", async () => {
  vi.mocked(get).mockResolvedValueOnce({ ...chapter, total: 0, toc: [], text: "" });
  openReader();
  expect(screen.getByRole("status").textContent).toContain("Loading");
  await screen.findByText("No chapters available.");
  expect(screen.queryByRole("article")).toBeNull();
});

it("does not show a mismatched revision as readable", async () => {
  vi.mocked(get).mockResolvedValueOnce({ ...chapter, revision: "c".repeat(64) });
  openReader();
  await screen.findByRole("alert");
  expect(screen.queryByRole("article")).toBeNull();
});

it("can retry a missing chapter at precisely the original pin", async () => {
  vi.mocked(get).mockRejectedValueOnce(new ApiError("not_found", 404, "missing", false))
    .mockResolvedValueOnce(chapter);
  openReader();
  await screen.findByText("Chapter or revision missing.");
  fireEvent.click(screen.getByRole("button", { name: "Retry" }));
  const article = await screen.findByRole("article");
  expect(article.querySelectorAll("p")).toHaveLength(2);
  expect(vi.mocked(get).mock.calls.map(call => call[0])).toEqual(
    Array(2).fill("/library-browser/editions/edition/reader/local/book/" + revision + "?chapter=3"),
  );
});
