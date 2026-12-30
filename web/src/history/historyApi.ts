import { get, post } from "../api/client";

interface Value {
  revision?: number;
  id?: string;
  value?: string;
  kind?: string;
  language?: string;
  label?: string;
  archived?: boolean;
}

export interface Change {
  seq: number;
  operation: string;
  group_id: string;
  recorded_at: string;
  actor: string;
  channel: string;
  origin: string;
  work_id?: string;
  edition_id?: string;
  other_work_id?: string;
  other_edition_id?: string;
  archived: boolean;
  before_known: boolean;
  before: Value;
  after: Value;
  undo: string;
  undo_reason?: string;
  correction?: string;
  reverses_seq?: number;
  reversed_by_seq?: number;
  outcome: string;
  action?: string;
  stage?: string;
  status?: string;
  job_id?: string;
  item_count?: number;
}

export interface HistoryList {
  items: Change[];
  coverage_since: string;
  next_cursor?: string;
}

export interface Detail {
  change: Change;
  titles: {
    target: string;
    id: string;
    text: string;
    before: string;
    after: string;
    truncated?: boolean;
  }[];
  truncated: boolean;
  version_id?: string;
  number?: number;
  attempt?: number;
  interval_seconds?: number;
  scan_result?: string;
  desired?: string;
  observed?: string;
  enabled?: boolean;
  mode?: string;
}

export function listChanges(
  filters: string,
  cursor: string,
  signal: AbortSignal,
): Promise<HistoryList> {
  const q = new URLSearchParams(filters);
  if (cursor) q.set("cursor", cursor);
  return get<HistoryList>("/changes?" + q.toString(), signal);
}

export function getChange(seq: number, signal: AbortSignal): Promise<Detail> {
  return get<Detail>("/changes/" + seq, signal);
}

export type PersonalEdit = { edition_id: string; base_revision: number } & (
  | { operation: "progress_recorded"; unit: "chapter"; position: string }
  | { operation: "rating_set"; rating: number }
);
export type Intent =
  | { seq: number }
  | { group_id: string }
  | { edits: PersonalEdit[] };
export type EditValue = Value & {
  total?: string;
  progress_label?: string;
  observed_at?: string;
};
export interface EditMember {
  target: {
    work_id: string;
    edition_id?: string;
    seq: number;
    revision: number;
  };
  operation: string;
  correction: string;
  current: EditValue;
  restore: EditValue;
  comment_changed?: boolean;
  unit?: string;
  titles?: Detail["titles"];
}
export interface Preview {
  members: EditMember[];
  blocked?: { seq: number; operation: string; reason: string }[];
  independent?: number[];
  token?: string;
  expires?: number;
}
export interface Commit {
  group_id: string;
  history_path: string;
  members: { seq: number; reverses_seq: number; revision: number }[];
}
export function previewEdits(intent: Intent, signal: AbortSignal) {
  return post<Preview>("/changes/preview", intent, signal);
}
export function confirmEdits(
  intent: Intent,
  token: string,
  request_id: string,
) {
  return post<Commit>("/changes/confirm", {
    intent,
    token,
    request_id,
    confirm: true,
  });
}

export type ClientRole = "full" | "admin" | "reader" | "editor" | "assistant";
export type AccessChange = {
  action: "pause" | "resume" | "lock" | "unlock" | "assign";
  work_id?: string;
  client_id?: string;
  profile?: ClientRole;
};
export interface AccessPreview {
  change: AccessChange;
  revision: number;
  actor: string;
  token: string;
  expires: number;
}
export interface AccessStatus {
  profile: ClientRole;
  actor: string;
  revision: number;
  paused: boolean;
  locked: boolean;
  work_id?: string;
  locks?: string[];
  more_clients?: boolean;
  more_locks?: boolean;
  clients?: { id: string; profile: ClientRole }[];
  events?: {
    seq: number;
    recorded_at: number;
    actor: string;
    channel: string;
    action: string;
    profile?: ClientRole;
    client_id?: string;
    work_id?: string;
  }[];
}
export function getAccess(work: string | undefined, signal: AbortSignal) {
  return get<AccessStatus>(
    "/access" + (work ? "?work_id=" + encodeURIComponent(work) : ""),
    signal,
  );
}
export function previewAccess(change: AccessChange) {
  return post<AccessPreview>("/access/preview", change);
}
export function confirmAccess(preview: AccessPreview) {
  return post("/access/confirm", { preview, confirm: true });
}

export interface Proposal {
  seq: number;
  version: string;
  proposer: string;
  profile: ClientRole;
  created_at: number;
  expires_at: number;
  plan: { members: EditMember[] };
  status: "pending" | "applied" | "stale" | "expired" | "rejected";
  reason?: string;
  reviewer?: string;
  decided_at?: number;
  receipt?: Omit<Commit, "history_path">;
}
export type Decision = "approve" | "reject";
export function proposeEdits(edits: PersonalEdit[], request_id: string) {
  return post<Proposal>("/proposals", { edits, request_id });
}
export function decideProposal(p: Proposal, action: Decision) {
  return post<Proposal>("/proposals/decision", {
    seq: p.seq,
    version: p.version,
    action,
    confirm: true,
  });
}
export function listProposals(
  status: string,
  before: number,
  signal: AbortSignal,
) {
  const q = new URLSearchParams();
  if (status) q.set("status", status);
  if (before) q.set("before", String(before));
  return get<{ items: Proposal[]; next?: number }>(
    "/proposals?" + q.toString(),
    signal,
  );
}
