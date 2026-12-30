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
interface Update {
  request_id: string;
  expected_revision: number;
  anchor: Pin & ReaderLocation;
  reread?: boolean;
  relocate?: boolean;
}
export type PositionState = "loading" | "ready" | "pending" | "saving" | "saved" | "failed" |
  "conflict" | "unavailable" | "relocate";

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
    data.anchor.text_sha256 !== body.anchor.text_sha256 || !readerLocationsEqual(data.anchor, body.anchor)) {
    throw new Error("Save unconfirmed");
  }
  return data;
}

// Created once per keyed chapter. Only explicit reader movement enters the
// queue. On transport failure retain the exact operation for an explicit retry.
class PositionWriter {
  private queued?: ReaderLocation;
  private attempted?: Update;
  private timer?: number;
  private running = false;
  private blocked = false;
  constructor(private edition: string, private pin: Pin, private status: ReadingStatus,
    private announce: (state: PositionState) => void) {}

  move(next: ReaderLocation) {
    if (this.blocked) return;
    this.queued = next;
    this.announce("pending");
    window.clearTimeout(this.timer);
    this.timer = window.setTimeout(() => this.flush(), 450);
  }

  retry() {
    this.blocked = false;
    this.flush();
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
          this.announce("conflict");
          return;
        }
        this.status = result;
        this.attempted = undefined;
      }
      this.announce("saved");
    } catch {
      this.blocked = true;
      this.announce("failed");
    } finally {
      this.running = false;
    }
  }
}

export function useReadingPosition(edition: string, pin: Pin | undefined, text: string, start: boolean) {
  const [state, setState] = useState<PositionState>(pin ? "loading" : "ready");
  const [initial, setInitial] = useState<ReaderLocation>();
  const writer = useRef<PositionWriter | undefined>(undefined);
  const intent = useRef(0);
  useEffect(() => {
    if (!pin) return;
    let active = true;
    const mark = () => { intent.current = performance.now() + 1200; };
    const key = (e: KeyboardEvent) => {
      if (["ArrowUp", "ArrowDown", "PageDown", "PageUp", " ", "Home", "End"].includes(e.key) &&
        !(e.target instanceof Element && e.target.closest("input,button,select,textarea,details"))) mark();
    };
    const drag = (e: PointerEvent) => { if (e.clientX >= document.documentElement.clientWidth) mark(); };
    const flush = () => writer.current?.flush();
    const hide = () => { if (document.visibilityState === "hidden") flush(); };
    void readPosition(edition, pin).then(value => {
      if (!active) return;
      if (!Number.isSafeInteger(value.revision) || value.revision < 0) throw new Error("Position unavailable");
      const saved = resumeLocation(pin, value, text);
      if (!start) setInitial(saved);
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
  }, [edition, pin, text, start]);
  return {
    state, initial,
    move(next: ReaderLocation) {
      if (state !== "relocate" && performance.now() < intent.current) writer.current?.move(next);
    },
    retry() { writer.current?.retry(); },
    relocate() { writer.current?.relocate(); },
  };
}
