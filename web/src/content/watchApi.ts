import { get, post } from "../api/client";
import type { ResolveWire } from "../add/addApi";

export interface WatchBook {
  url: string;
  title: string;
  edition_id?: string;
  watch_id?: string;
}
export interface Confirmation extends WatchBook {
  request_id: string;
  monitor: boolean;
  expect_new: boolean;
  distinct_token?: string;
}

export interface WatchLink {
  watch_id: string;
  edition_id: string;
  source_id: string;
  owned: boolean;
  desired: "active" | "paused" | "detached";
  observed: "active" | "paused" | "removed" | "unknown" | "unavailable";
  revision: number;
}

export interface WatchView {
  canonical_url: string;
  source_id: string;
  title: string;
  bound: boolean;
  work_id?: string;
  edition_id?: string;
  match?: ResolveWire;
  link?: WatchLink;
  remote?: {
    watch_id: string;
    original_title: string;
    enabled: boolean;
    interval_seconds: number;
    can_scan: boolean;
    last_checked_at: string | null;
    check_failed?: boolean;
    catalog_complete?: boolean;
    last_success_at: string | null;
    next_check_at: string | null;
    removed_at: string | null;
  };
  scan?: {
    outcome: "unknown" | "limited" | "failed" | "unchanged" | "baseline" | "ok";
    partial?: boolean;
    events_created?: number;
    next_allowed_at?: string;
    last_success_at?: string;
  };
  issue?: string;
  reconciled?: boolean;
}

export type WatchAction = "scan" | "pause" | "resume" | "disconnect" | "reconnect" | "interval";

export const previewWatch = (book: WatchBook) => post<WatchView>("/library-browser/watch/preview", book);
export const confirmWatch = (input: Confirmation) => post<WatchView>("/library-browser/watch/confirm", input);
export const watchPath = (edition: string, source: string) =>
  "/library-browser/editions/" + encodeURIComponent(edition) + "/watch/" + encodeURIComponent(source);

export const watchStatus = (edition: string, source: string) => get<WatchView>(watchPath(edition, source));
export const changeWatch = (link: WatchLink, action: WatchAction, interval?: number) =>
  post<WatchView>(watchPath(link.edition_id, link.source_id), {
    action, revision: link.revision, interval_seconds: interval,
  });
