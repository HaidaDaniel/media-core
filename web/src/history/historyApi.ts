import { get } from "../api/client";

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
