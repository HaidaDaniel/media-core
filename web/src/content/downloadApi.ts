import { get, post } from "../api/client";

export interface ChapterOffer {
  number: number;
  active: boolean;
  local: boolean;
  changed: boolean;
  removed: boolean;
}

export interface DownloadBatch {
  id: string;
  count: number;
  status: string;
  attempts: number;
  max_attempts: number;
  created_at: string;
  published_revision?: string;
  reason?: string;
  failure_id?: string;
}

interface Attempt {
  id: string;
  job_id: string;
  status: string;
  attempt: number;
  started_at: string;
  finished_at?: string;
}

export type DownloadMode = "manual" | "automatic";
export type CatalogState = "ready" | "unlinked" | "detached" | "unbound" | "paused" | "unavailable"
  | "quarantined" | "awaiting_inventory" | "sync_pending";

export interface DownloadPlan {
  edition_id: string;
  source_id: string;
  state: CatalogState;
  plan_id?: string;
  generation?: string;
  observed_at?: string;
  revision?: string;
  policy: { provider: string; source_id: string; mode: DownloadMode; enabled: boolean };
  available: number;
  missing: number;
  changed: number;
  local: number;
  removed: number;
  active: number;
  page: number;
  pages: number;
  chapters: ChapterOffer[];
  jobs: DownloadBatch[];
  runs: Attempt[];
  next_jobs?: string;
  next_runs?: string;
}

export interface Paging {
  page: number;
  jobs_before?: string;
  runs_before?: string;
}

export type DownloadIntent = { intent_id: string; plan_id: string; confirm: true } & (
  | { action: "missing" | "all" }
  | { action: "selected" | "refresh"; chapters: number[] }
  | { action: "retry"; job_id: string; failure_id: string }
);

export interface DownloadReceipt {
  jobs: string[];
  queued: number;
  active: number;
  present: number;
  unavailable: number;
}

function path(edition: string, code: string) {
  return "/library-browser/editions/" + encodeURIComponent(edition) + "/downloads/" + encodeURIComponent(code);
}

export async function downloadPlan(edition: string, code: string, paging: Paging, signal: AbortSignal) {
  const query = new URLSearchParams({ page: String(paging.page) });
  if (paging.jobs_before) query.set("jobs_before", paging.jobs_before);
  if (paging.runs_before) query.set("runs_before", paging.runs_before);
  const plan = await get<DownloadPlan>(path(edition, code) + "?" + query, signal);
  const states: CatalogState[] = ["ready", "unlinked", "unbound", "detached", "paused", "unavailable",
    "quarantined", "awaiting_inventory", "sync_pending"];
  if (!states.includes(plan.state) || plan.edition_id !== edition || plan.source_id !== code || plan.policy.provider !== "narou" ||
    plan.policy.source_id !== code || !["manual", "automatic"].includes(plan.policy.mode) ||
    typeof plan.policy.enabled !== "boolean" || plan.page !== paging.page ||
    !Array.isArray(plan.chapters) || !Array.isArray(plan.jobs) || !Array.isArray(plan.runs) ||
    (plan.state === "ready" && (!plan.plan_id || !plan.generation || !plan.policy.enabled))) {
    throw new Error("Unconfirmed download plan");
  }
  return plan;
}

export function requestDownloads(edition: string, code: string, intent: DownloadIntent, signal: AbortSignal) {
  return post<DownloadReceipt>(path(edition, code), intent, signal);
}
