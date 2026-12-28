// Explicit "find missing covers" panel. Nothing runs on page load and there
// is no polling: each batch is a user action with a bounded limit of five,
// visible offset/total progress, a Cancel action and per-item user choice.
// A cover is only written when the user picks a candidate, and replacing an
// existing user-selected cover needs the explicit replace checkbox.
import { useEffect, useRef, useState } from "react";
import type { JSX } from "react";
import { useNotify } from "../ui/Notifications";
import { ApiError } from "../api/client";
import { Badge, Button, Input } from "../ui";
import {
  findMissingCovers,
  previewTokenFromImageUrl,
  selectArtwork,
  type ArtworkCandidate,
  type ArtworkView,
  type MissingCoverItem,
} from "./artworkApi";
import { CoverImage } from "./CoverImage";

const PAGE_SIZE = 5;

export interface FindMissingCoversProps {
  onCoverSelected?: (artwork: ArtworkView) => void;
}

function errorMessage(err: unknown): string {
  return err instanceof ApiError ? err.message : "cover lookup failed; try again";
}

function statusTone(status: MissingCoverItem["status"]): "success" | "warning" | "danger" | "info" {
  if (status === "suggested") return "success";
  if (status === "ambiguous") return "warning";
  if (status === "error") return "danger";
  if (status === "timeout" || status === "unsupported") return "warning";
  return "info";
}

function statusText(status: MissingCoverItem["status"]): string {
  if (status === "suggested") return "one suggestion";
  if (status === "ambiguous") return "several candidates";
  if (status === "error") return "lookup error";
  if (status === "timeout") return "timed out; retry this batch";
  if (status === "unsupported") return "no provider for this kind";
  return "not found";
}

function isAbort(err: unknown): boolean {
  return (err as { name?: string } | null)?.name === "AbortError";
}

export function FindMissingCovers({ onCoverSelected }: FindMissingCoversProps): JSX.Element {
  const notify = useNotify();
  const [items, setItems] = useState<MissingCoverItem[]>([]);
  const [nextCursor, setNextCursor] = useState("");
  const [timeoutStart, setTimeoutStart] = useState<number | null>(null);
  const [lastCursor, setLastCursor] = useState("");
  const [total, setTotal] = useState<number | null>(null);
  const [busy, setBusy] = useState(false);
  const [started, setStarted] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [replaceIds, setReplaceIds] = useState<Set<string>>(new Set());
  const [saved, setSaved] = useState<Record<string, ArtworkView>>({});
  const [saving, setSaving] = useState(false);
  const abortRef = useRef<AbortController | null>(null);

  useEffect(() => {
    return () => {
      abortRef.current?.abort();
    };
  }, []);

  async function run(cursor: string, replaceFrom: number | null = null): Promise<void> {
    if (busy || saving) return;
    const controller = new AbortController();
    abortRef.current = controller;
    const start = items.length;
    setLastCursor(cursor);
    setBusy(true);
    setError(null);
    try {
      const page = await findMissingCovers({ limit: PAGE_SIZE, cursor }, controller.signal);
      const timedOut = page.items.some((item) => item.status === "timeout");
      setItems((prev) => {
        if (replaceFrom !== null) return [...prev.slice(0, replaceFrom), ...page.items];
        return cursor === "" ? page.items : [...prev, ...page.items];
      });
      setTimeoutStart(timedOut ? (replaceFrom ?? (cursor === "" ? 0 : start)) : null);
      setNextCursor(timedOut ? "" : page.next_cursor);
      setTotal(page.total_missing);
      setStarted(true);
    } catch (err) {
      if (!isAbort(err)) setError(errorMessage(err));
    } finally {
      if (abortRef.current === controller) {
        abortRef.current = null;
        setBusy(false);
      }
    }
  }

  function cancel(): void {
    abortRef.current?.abort();
    abortRef.current = null;
    setBusy(false);
    setError(null);
  }

  function startOver(): void {
    setSaved({});
    setReplaceIds(new Set());
    setItems([]);
    setNextCursor("");
    setTimeoutStart(null);
    setTotal(null);
    setStarted(false);
    void run("", 0);
  }

  function toggleReplace(workId: string): void {
    setReplaceIds((prev) => {
      const next = new Set(prev);
      if (next.has(workId)) next.delete(workId);
      else next.add(workId);
      return next;
    });
  }

  async function choose(work: MissingCoverItem["work"], candidate: ArtworkCandidate): Promise<void> {
    if (busy || saving) return;
    const token = candidate.preview_token || previewTokenFromImageUrl(candidate.image_url);
    if (token === "") {
      setError("This candidate has no local preview token and cannot be selected.");
      return;
    }
    setError(null);
    setSaving(true);
    try {
      const result = await selectArtwork({
        work_id: work.id,
        preview_token: token,
        replace: replaceIds.has(work.id),
      });
      setSaved((prev) => ({ ...prev, [work.id]: result.artwork }));
      setTotal((prev) => (prev === null ? null : Math.max(0, prev - 1)));
      notify({ tone: "success", message: "Cover saved", detail: work.title });
      onCoverSelected?.(result.artwork);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setSaving(false);
    }
  }

  const hasMore = nextCursor !== "";

  return (
    <section className="artwork-find-panel" aria-label="Cover discovery">
      <div className="artwork-find-heading">
        <h3>Find missing covers</h3>
        <Button onClick={startOver} disabled={busy || saving}>
          {started ? "Start over" : "Find missing covers"}
        </Button>
      </div>
      <p className="login-hint">
        Searches a small batch at a time. Covers are never selected automatically.
      </p>

      {started && (
        <p className="artwork-progress" aria-live="polite">
          {items.length} checked · {total ?? "?"} missing now
          {saving && " · Saving cover…"}
        </p>
      )}

      {error !== null && (
        <div className="library-error" role="alert">
          <p>{error}</p>
          <Button size="sm" onClick={() => void run(nextCursor)}>
            Retry
          </Button>
        </div>
      )}

      {busy && (
        <div className="quick-add-actions">
          <span className="shell-loading">Checking up to {PAGE_SIZE} works…</span>
          <Button variant="danger" size="sm" onClick={cancel}>
            Cancel
          </Button>
        </div>
      )}

      {!busy && started && hasMore && (
        <div className="quick-add-actions">
          <Button disabled={saving} onClick={() => void run(nextCursor)}>Check next {PAGE_SIZE}</Button>
        </div>
      )}

      {!busy && timeoutStart !== null && (
        <div className="quick-add-actions">
          <Button disabled={saving} onClick={() => void run(lastCursor, timeoutStart)}>Retry this batch</Button>
        </div>
      )}

      {items.length > 0 && (
        <ul className="artwork-results">
          {items.map((item) => (
            <li className="artwork-result" key={item.work.id}>
              <CoverImage
                src={saved[item.work.id]?.image_url ?? item.candidates[0]?.image_url ?? null}
                label={item.work.title}
                className="artwork-result-cover"
              />
              <div className="artwork-result-body">
                <p>
                  <strong>{item.work.title}</strong> <Badge>{item.work.kind}</Badge>
                </p>
                <p>
                  <Badge tone={statusTone(item.status)}>{statusText(item.status)}</Badge>
                </p>
                {saved[item.work.id] !== undefined ? (
                  <p className="cover-pick-note">Cover saved: {saved[item.work.id]?.title}</p>
                ) : item.status === "not_found" ||
                  item.status === "error" ||
                  item.status === "timeout" ||
                  item.status === "unsupported" ? (
                  <p className="artwork-notice">
                    {item.status === "error"
                      ? "This lookup failed; no cover was changed."
                      : item.status === "timeout"
                        ? "This lookup timed out; nothing was changed. Retry the batch."
                        : item.status === "unsupported"
                          ? "No verified provider covers this format; nothing was changed."
                          : "No candidate met the match rules; nothing was changed."}
                  </p>
                ) : (
                  <>
                    <label className="artwork-replace">
                      <Input
                        type="checkbox"
                        checked={replaceIds.has(item.work.id)}
                        onChange={() => toggleReplace(item.work.id)}
                      />
                      Replace an existing cover (only with your explicit go-ahead)
                    </label>
                    <ul className="artwork-candidates">
                      {item.candidates.map((candidate, index) => (
                        <li
                          className="artwork-candidate"
                          key={`${candidate.provider}/${candidate.external_id}/${index}`}
                        >
                          <CoverImage
                            src={candidate.image_url}
                            label={candidate.title}
                            className="artwork-candidate-cover"
                          />
                          <div className="artwork-candidate-meta">
                            <span>{candidate.title}</span>
                            <Badge>{candidate.kind}</Badge>
                            <span>{candidate.provider}</span>
                          </div>
                          <Button
                            size="sm"
                            disabled={
                              busy || saving ||
                              (candidate.preview_token || previewTokenFromImageUrl(candidate.image_url)) === ""
                            }
                            onClick={() => void choose(item.work, candidate)}
                          >
                            Use this cover
                          </Button>
                        </li>
                      ))}
                    </ul>
                  </>
                )}
                {!saved[item.work.id] && (
                  <a href={`/works/${encodeURIComponent(item.work.id)}`}>Open work for more cover options</a>
                )}
              </div>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
