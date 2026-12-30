import { useEffect, useRef, useState } from "react";
import { get, getCSRFToken, newRequestID, type Envelope } from "../api/client";
import { normalizeReaderLocation, readerLocationsEqual, type ReaderLocation } from "./renderer";

export interface Pin {
  provider: string;
  source_id: string;
  content_revision: string;
  chapter: number;
  chapter_key: string;
  text_sha256: string;
  selection?: number;
  version_id?: string;
  language?: string;
}
export interface ReadingStatus {
  revision: number;
  edition_revision: number;
  anchor: (Pin & ReaderLocation) | null;
  relocation_required: boolean;
  completed: number;
}
export interface BookmarkList {
  revision: number;
  items: {id:string; name:string; anchor:Pin & ReaderLocation; stale:boolean}[];
}
export const bookmarkURL = (edition: string) => "/library-browser/editions/" + encodeURIComponent(edition) + "/bookmarks";

interface Update {
  request_id: string;
  expected_revision: number;
  anchor: Pin & ReaderLocation;
  complete?: boolean;
  edition_revision?: number;
  reread?: boolean;
  relocate?: boolean;
}
export type PositionState = "loading" | "ready" | "pending" | "saving" | "saved" | "failed" |
  "conflict" | "unavailable" | "relocate" | "completed" | "historical" | "missing";

export function positionLink(edition: string, a: Pin) {
  const path = [edition, a.provider, a.source_id, a.content_revision, a.chapter].map(encodeURIComponent).join("/");
  const query = new URLSearchParams({ key: a.chapter_key });
  if (a.selection && a.language) {
    query.set("language", a.language);
    query.set("selection", String(a.selection));
  }
  return "/read/" + path + "?" + query;
}

export interface Comparison {
  saved: ReadingStatus;
  scoped?: ReadingStatus;
  target: Update;
}

const endpoint = (edition: string) => "/library-browser/editions/" + encodeURIComponent(edition) + "/reading-anchor";

// A navigation flush can finish after the next chapter has mounted. Wait
// for the previous owner of the revision before loading it in this tab.
const writes = new Map<string, Promise<void>>();
export async function readPosition(edition: string, pin?: Pin) {
  await writes.get(edition);
  const query = pin ? "?" + new URLSearchParams({
    provider: pin.provider, source_id: pin.source_id, selection: String(pin.selection ?? 0),
  }) : "";
  return get<ReadingStatus>(endpoint(edition) + query);
}

// A stale edition-wide location can belong to a translated version. A
// scoped original alone would miss the required restart after replacement.
async function chapterPosition(edition: string, pin: Pin) {
  const global = await readPosition(edition);
  const a = global.anchor;
  if (!a || (a.provider === pin.provider && a.source_id === pin.source_id &&
    ((a.selection ?? 0) === (pin.selection ?? 0) || (global.relocation_required && a.chapter_key === pin.chapter_key)))) {
    return global;
  }
  const scoped = await readPosition(edition, pin);
  if (scoped.revision !== global.revision) throw new Error("Position changed while loading");
  return scoped;
}

export function resumeLocation(pin: Pin, status: ReadingStatus, text: string): ReaderLocation | undefined {
  const a = status.anchor;
  if (status.relocation_required || !a || a.provider !== pin.provider || a.source_id !== pin.source_id ||
    a.chapter !== pin.chapter || a.chapter_key !== pin.chapter_key || a.content_revision !== pin.content_revision ||
    a.text_sha256 !== pin.text_sha256 || (a.selection ?? 0) !== (pin.selection ?? 0) ||
    a.language !== pin.language || a.version_id !== pin.version_id) return;
  const normalized = normalizeReaderLocation(text, a);
  return readerLocationsEqual(normalized, a) ? normalized : undefined;
}

// This POST must be allowed to finish across pagehide. Same-origin session,
// in-memory CSRF token and request ID match the normal API client.
async function writePosition(edition: string, body: Update): Promise<ReadingStatus | "conflict"> {
  const token = getCSRFToken();
  if (!token) throw new Error("Session unavailable");
  const res = await fetch("/api/v1" + endpoint(edition), {
    method: "POST", credentials: "same-origin", keepalive: true,
    headers: { "Content-Type": "application/json", "X-CSRF-Token": token },
    body: JSON.stringify(body),
  });
  if (res.status === 409) return "conflict";
  const reply: Envelope<ReadingStatus> = await res.json();
  const data = reply.data;
  if (!res.ok || !reply.ok || !data?.anchor || !Number.isSafeInteger(data.revision) ||
    data.revision < body.expected_revision || data.anchor.chapter_key !== body.anchor.chapter_key ||
    data.anchor.text_sha256 !== body.anchor.text_sha256 || !readerLocationsEqual(data.anchor, body.anchor) ||
    data.anchor.selection !== body.anchor.selection || data.anchor.version_id !== body.anchor.version_id ||
    data.anchor.language !== body.anchor.language || data.anchor.chapter !== body.anchor.chapter ||
    data.anchor.source_id !== body.anchor.source_id || data.anchor.provider !== body.anchor.provider ||
    data.anchor.content_revision !== body.anchor.content_revision ||
    (body.complete && (!data.completed || data.revision <= body.expected_revision))) {
    throw new Error("Save unconfirmed");
  }
  return data;
}

// Created once per keyed chapter. Only explicit reader movement enters the
// queue. On transport failure retain the exact operation for an explicit retry.
class PositionWriter {
  private queued?: ReaderLocation;
  private lastIntent?: ReaderLocation;
  private attempted?: Update;
  private timer?: number;
  private running = false;
  private blocked = false;
  constructor(private edition: string, private pin: Pin, private status: ReadingStatus,
    private announce: (state: PositionState) => void) {}

  move(next: ReaderLocation) {
    if (this.blocked) return;
    this.lastIntent = next;
    this.queued = next;
    // A queued movement must not re-enable completion during a network write.
    if (!this.running) this.announce("pending");
    window.clearTimeout(this.timer);
    this.timer = window.setTimeout(() => this.flush(), 450);
  }

  retry() {
    this.blocked = false;
    this.flush();
  }

  complete(location: ReaderLocation) {
    if (this.running || this.blocked) return;
    this.attempted = { ...this.body(this.lastIntent ?? location), complete: true, edition_revision: this.status.edition_revision };
    this.queued = undefined;
    this.flush();
  }

  async compare(): Promise<Comparison> {
    if (!this.attempted || !this.blocked) throw new Error("No conflict");
    const saved = await readPosition(this.edition);
    const a = saved.anchor;
    if (!a || (a.provider === this.pin.provider && a.source_id === this.pin.source_id && a.selection === this.pin.selection)) {
      return { saved, target: this.attempted };
    }
    const scoped = await readPosition(this.edition, this.pin);
    if (scoped.revision !== saved.revision) throw new Error("Position changed while comparing");
    return { saved, scoped, target: this.attempted };
  }

  confirm({ saved, target }: Comparison) {
    if (!this.blocked || target !== this.attempted || (saved.relocation_required && !target.relocate)) return;
    this.status = saved;
    this.attempted = { ...this.body(target.anchor), reread: true, relocate: target.relocate,
      ...(target.complete ? {complete: true, edition_revision: saved.edition_revision} : {}) };
    this.retry();
  }

  relocate() {
    this.attempted = this.body({ paragraph: 0, offset: 0 });
    this.attempted.relocate = true;
    this.retry();
  }

  private body(location: ReaderLocation): Update {
    return { request_id: newRequestID(), expected_revision: this.status.revision, anchor: { ...this.pin, ...location } };
  }

  flush() {
    window.clearTimeout(this.timer);
    if (this.running || this.blocked || (!this.attempted && !this.queued)) return;
    this.running = true;
    const save = this.drain();
    writes.set(this.edition, save);
    void save.finally(() => { if (writes.get(this.edition) === save) writes.delete(this.edition); });
  }

  private async drain() {
    let completed = false;
    try {
      while (this.attempted || this.queued) {
        if (!this.attempted && this.queued) {
          this.attempted = this.body(this.queued);
          this.queued = undefined;
        }
        this.announce("saving");
        const result = await writePosition(this.edition, this.attempted!);
        if (result === "conflict") {
          this.blocked = true;
          // Never publish another, unseen queued location after confirming this one.
          if (this.queued && !this.attempted?.complete && !this.attempted?.relocate) this.attempted = this.body(this.queued);
          this.queued = undefined;
          this.announce("conflict");
          return;
        }
        completed ||= !!this.attempted?.complete;
        this.status = result;
        this.attempted = undefined;
      }
      this.announce(completed ? "completed" : "saved");
    } catch {
      this.blocked = true;
      this.announce("failed");
    } finally {
      this.running = false;
    }
  }
}

export function useReadingPosition(edition: string, pin: Pin | undefined, text: string, start: boolean, bookmark?:string) {
  const [state, setState] = useState<PositionState>(pin ? "loading" : "ready");
  const [initial, setInitial] = useState<ReaderLocation>();
  const [comparison, setComparison] = useState<Comparison>();
  const [compareError, setCompareError] = useState(false);
  const writer = useRef<PositionWriter | undefined>(undefined);
  const intent = useRef(0);
  // A bookmark follows the visible passage even while the progress writer
  // is paused with an unresolved conflict or an unconfirmed request.
  const passage = useRef<ReaderLocation | undefined>(undefined);
  useEffect(() => {
    if (!pin) return;
    let active = true;
    const mark = () => {
      intent.current = document.querySelector("dialog[open]") ? 0 : performance.now() + 1200;
    };
    const key = (e: KeyboardEvent) => {
      if (["ArrowUp", "ArrowDown", "PageDown", "PageUp", " ", "Home", "End"].includes(e.key) &&
        !(e.target instanceof Element && e.target.closest("input,button,select,textarea,details"))) mark();
    };
    const drag = (e: PointerEvent) => { if (e.clientX >= document.documentElement.clientWidth) mark(); };
    const flush = () => writer.current?.flush();
    const hide = () => { if (document.visibilityState === "hidden") flush(); };
    void chapterPosition(edition, pin).then(async value => {
      if (bookmark) {
        const data = await get<BookmarkList>(bookmarkURL(edition));
        if (!active) return;
        const item = data.items.find(b => b.id === bookmark);
        const location = item && resumeLocation(pin, {...value,anchor:item.anchor,relocation_required:false}, text);
        if (!item || !location) {
          setState("missing");
          return;
        }
        setInitial(location);
        if (item.stale) {
          setState("historical");
          return;
        }
      }
      if (!active) return;
      if (!Number.isSafeInteger(value.revision) || value.revision < 0) throw new Error("Position unavailable");
      if (value.relocation_required && value.anchor?.chapter_key === pin.chapter_key &&
        value.anchor.content_revision === pin.content_revision) {
        setState("historical");
        return;
      }
      const saved = resumeLocation(pin, value, text);
      if (!start && !bookmark) setInitial(saved);
      writer.current = new PositionWriter(edition, pin, value, next => { if (active) setState(next); });
      setState(value.relocation_required && value.anchor?.chapter_key === pin.chapter_key ? "relocate" : "ready");
    }).catch(() => { if (active) setState("unavailable"); });
    window.addEventListener("wheel", mark, {passive:true});
    window.addEventListener("touchmove", mark, {passive:true});
    window.addEventListener("pointerdown", drag);
    window.addEventListener("keydown", key);
    window.addEventListener("pagehide", flush);
    document.addEventListener("visibilitychange", hide);
    return () => {
      active = false;
      window.removeEventListener("wheel", mark);
      window.removeEventListener("touchmove", mark);
      window.removeEventListener("pointerdown", drag);
      window.removeEventListener("keydown", key);
      window.removeEventListener("pagehide", flush);
      document.removeEventListener("visibilitychange", hide);
      flush();
      writer.current = undefined;
    };
  }, [edition, pin, text, start, bookmark]);
  return {
    state, initial, edition, comparison, compareError,
    currentPoint: () => passage.current ?? initial ?? {paragraph:0,offset:0},
    async compare() {
      setCompareError(false);
      try {
        setComparison(await writer.current?.compare());
      } catch {
        setCompareError(true);
      }
    },
    confirm() {
      if (comparison) writer.current?.confirm(comparison);
      setComparison(undefined);
    },
    complete() {
      // Layout and focus changes can expose the previous line after reflow.
      // Only reader intent or the exact restored position may update progress.
      writer.current?.complete(initial ?? {paragraph:0, offset:0});
    },
    move(next: ReaderLocation, source?: "turn") {
      if (document.querySelector("dialog[open]")) return;
      if (source !== "turn" && performance.now() >= intent.current) return;
      passage.current = next;
      if (state !== "relocate") writer.current?.move(next);
    },
    retry() { writer.current?.retry(); },
    relocate() { writer.current?.relocate(); },
  };
}
