import { ApiError, getCSRFToken, post } from "../api/client";

export interface Selection {
  provider: string;
  source_id: string;
  revision: string;
  language?: string;
  version_id?: string;
  format: "epub" | "txt";
  first: number;
  last: number;
  keys?: string[];
}

export interface Part {
  key: string;
  label: string;
  title?: string;
}

export interface Plan {
  title: string;
  chapters: Part[];
  omitted: Part[];
  token?: string;
  expires: number;
  max_bytes: number;
}

function path(edition: string) {
  return "/library-browser/editions/" + encodeURIComponent(edition) + "/book-export";
}

export function previewBook(edition: string, selection: Selection, signal: AbortSignal) {
  return post<Plan>(path(edition) + "/preview", selection, signal);
}

export async function downloadBook(edition: string, selection: Selection, plan: Plan,
  authorize: boolean, gaps: boolean, signal: AbortSignal) {
  const csrf = getCSRFToken();
  if (!csrf || !plan.token || plan.expires * 1000 <= Date.now()) {
    throw new ApiError("forbidden", 403, "expired", false);
  }
  const response = await fetch("/api/v1" + path(edition), {
    method: "POST", credentials: "same-origin", redirect: "error", signal,
    headers: { "Content-Type": "application/json", "X-CSRF-Token": csrf },
    body: JSON.stringify({ selection, token: plan.token, authorize_export: authorize, accept_omissions: gaps }),
  });
  if (response.status !== 200) {
    throw new ApiError("internal_error", response.status, "unavailable", false);
  }
  const mime = selection.format === "txt" ? "text/plain" : "application/epub+zip";
  const length = Number(response.headers.get("Content-Length"));
  if (response.headers.get("Content-Type")?.split(";")[0] !== mime ||
      !Number.isInteger(length) || length < 1 || length > Math.min(plan.max_bytes, 8 << 20)) {
    await response.body?.cancel();
    throw new Error("Invalid file");
  }
  const blob = await response.blob();
  if (blob.size !== length) throw new Error("Incomplete file");
  signal.throwIfAborted();
  const link = document.createElement("a");
  const url = URL.createObjectURL(blob);
  try {
    link.href = url;
    link.download = "book." + selection.format;
    link.click();
  } finally {
    window.setTimeout(() => URL.revokeObjectURL(url), 1000);
  }
}
