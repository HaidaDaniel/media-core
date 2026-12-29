import { useEffect, useRef, useState } from "react";
import { useBookDiscovery } from "../artwork/BookCatalog";
import { ApiError, newRequestID } from "../api/client";
import { Button, Input } from "../ui";
import { getWork, type WorkViewWire } from "../work/workApi";
import { isBook } from "../reader/OriginalLinks";
import { confirmWatch, previewWatch, type Confirmation, type WatchView } from "./watchApi";
import "./Watch.css";

export function watchIssue(code: string) {
  switch (code) {
    case "watcher_binding_changed": return "The publication binding has changed. Review the source before checking again.";
    case "watcher_inactive": return "Monitoring is paused or the watch was removed.";
    case "watcher_scan_unknown": return "Scan outcome unknown. Refresh status before another check.";
    case "watcher_timeout": return "The check timed out. Refresh status before trying again.";
    case "watcher_scan_failed": return "The latest check failed. Saved chapters are unchanged.";
    case "watcher_policy_denied": return "Source access is not approved. Monitoring is blocked.";
    case "watcher_disabled": return "Monitoring is not configured.";
    case "watcher_write_disabled": return "Release Watcher is read-only.";
    case "watcher_reconciliation_required": return "Watch identity is uncertain. Enter the existing watch ID and preview again.";
    case "watcher_unauthorized": return "Release Watcher did not accept the server credentials.";
    case "watcher_rate_limited": return "Release Watcher has reached its request limit. Try later.";
    case "watcher_invalid_request": return "Check the watch ID and book URL.";
    case "watcher_unsupported": return "This version of Release Watcher lacks the requested operation.";
    case "watcher_not_found": return "This watch was not found. Check its ID.";
    default: return "Release Watcher is unavailable. Refresh its status before retrying.";
  }
}

export function watchError(error: unknown) {
  if (!(error instanceof ApiError)) return "The request failed. Retry when the service is available.";
  if (error.code === "config_error") return "Content storage is not configured. Manual catalog entry is available.";
  if (error.code === "invalid_argument") return "Check the book URL and details. A chapter or another source can be added as a manual reference.";
  if (error.isConflict || error.code === "revision_conflict") return "The selection changed or conflicts with another edition. Refresh before confirming.";
  if (error.isUnauthorized) return "Check your session and access before retrying.";
  return error.message;
}

// Resolve candidate titles for display. The selected edition still goes
// through the same server-side identity and ownership checks.
function MatchChoices({ ids, choose }: { ids: string[]; choose: (edition: string) => void }) {
  return <>{ids.map(id => <Candidate key={id} id={id} choose={choose} />)}</>;
}

function Candidate({ id, choose }: { id: string; choose: (edition: string) => void }) {
  const [work, setWork] = useState<WorkViewWire>();
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    let live = true;
    getWork(id).then(w => { if (live && w.id === id) setWork(w); }).catch(() => { if (live) setFailed(true); });
    return () => { live = false; };
  }, [id]);
  return <div className="watch-match">
    <a href={"/works/" + encodeURIComponent(id)} target="_blank" rel="noreferrer">
      {work?.titles.map(t => t.text).join(" · ") || "Review matching work"} ↗
    </a>
    {failed && <small>Details are unavailable. Preview again to retry.</small>}
    {work?.editions.filter(e => isBook(e.kind)).map((e, index) =>
      <Button key={e.id} onClick={() => choose(e.id)}>Use {e.kind.replaceAll("_", " ")} · {e.language ?? "unknown language"}{work.editions.length > 1 ? " · #" + (index + 1) : ""}</Button>
    )}
  </div>;
}

interface Props {
  edition?: string;
  initialURL?: string;
  initialTitle?: string;
  onSaved?: (value: WatchView) => void;
}

export function WatchForm({ edition, initialURL = "", initialTitle = "", onSaved }: Props) {
  const pinned = !!edition && !!initialURL;
  const [url, setUrl] = useState(initialURL);
  const discovery = useBookDiscovery();
  // Only typed metadata or the current edition can supply a fallback.
  // A discovered title belongs to the preview that returned it.
  const [title, setTitle] = useState(initialTitle);
  const [watchID, setWatchID] = useState("");
  const [view, setView] = useState<WatchView>();
  const [distinct, setDistinct] = useState(false);
  const [saved, setSaved] = useState(false);
  const [error, setError] = useState("");
  const [pending, setPending] = useState("");
  const preview = useRef<HTMLDivElement>(null);
  const optionalID = useRef<HTMLDetailsElement>(null);
  const intent = useRef<Confirmation | undefined>(undefined);

  useEffect(() => {
    if (!pending && view) preview.current?.focus();
  }, [view, pending]);

  function invalidate() {
    setView(undefined);
    setError("");
    setDistinct(false);
    setSaved(false);
    intent.current = undefined;
  }

  async function inspect(target = edition) {
    if (pending) return;
    invalidate();
    setPending("Checking source…");
    try {
      const next = await previewWatch({ url: pinned ? initialURL : url.trim(), edition_id: target, title: title.trim(), watch_id: watchID.trim() || undefined });
      if ((target && next.edition_id !== target) || (pinned && next.canonical_url !== initialURL)) throw new Error();
      setView(next);
      if (optionalID.current && next.issue === "watcher_reconciliation_required") optionalID.current.open = true;
    } catch (e) { setError(watchError(e)); }
    finally { setPending(""); }
  }

  async function save(monitor: boolean) {
    if (!view || pending) return;
    setError("");
    setPending("Saving source…");
    const previous = intent.current;
    const request: Confirmation = previous && previous.monitor === monitor ? previous : {
      url: view.canonical_url, title: view.title, edition_id: view.edition_id,
      request_id: newRequestID(), monitor, expect_new: !view.edition_id,
      watch_id: monitor ? view.remote?.watch_id : undefined,
      distinct_token: distinct ? view.match?.candidate_token ?? undefined : undefined,
    };
    intent.current = request;
    try {
      const next = await confirmWatch(request);
      if (next.source_id !== view.source_id || next.canonical_url !== request.url ||
          (request.edition_id && next.edition_id !== request.edition_id)) throw new Error();
      // An unbound monitoring failure carries no catalog decision. Keep
      // the preview token for explicit local fallback on the same book.
      setView(next.issue && !next.bound ? { ...view, issue: next.issue } : next);
      if (!view.bound && request.expect_new && next.bound && next.work_id) discovery.start(next.work_id);
      if (optionalID.current && next.issue === "watcher_reconciliation_required") optionalID.current.open = true;
      if (next.bound && next.issue && !view.bound) {
        // Local binding commits before watch creation. Refresh the edition
        // even when the remote operation has not completed.
        onSaved?.(next);
      } else if (next.bound && !next.issue && (!monitor || next.link)) {
        onSaved?.(next);
        setSaved(true);
      } else if (!next.issue) {
        setError("Confirmation is incomplete. Preview the source again.");
      }
    } catch (e) { setError(watchError(e)); }
    finally { setPending(""); }
  }

  const candidates = view?.match?.outcome === "candidates" && !distinct;
  const matchIDs = [...new Set((view?.match?.candidates ?? []).map(c => c.work_id))];
  return <form className="watch-form" onSubmit={e => { e.preventDefault(); void inspect(); }}>
    <fieldset disabled={!!pending}>
      <label>Narou book URL
        <Input type="url" readOnly={pinned} placeholder="https://ncode.syosetu.com/…" value={url} autoComplete="off" required
          onChange={e => {
            if (saved) setTitle(initialTitle);
            if (url.trim() && e.target.value.trim() !== url.trim()) setWatchID("");
            setUrl(e.target.value);
            invalidate();
          }} />
      </label>
      <label>Book title
        <Input readOnly={pinned} value={view?.title || title} placeholder="Use saved metadata if available" maxLength={512}
          onChange={e => { setTitle(e.target.value); invalidate(); }} />
      </label>
      <details ref={optionalID}>
        <summary>Use an existing watch ID</summary>
        <label>Watch ID
          <Input value={watchID} maxLength={64} onChange={e => { setWatchID(e.target.value); invalidate(); }} />
        </label>
      </details>
      <Button type="submit" disabled={!url.trim()}>Preview source</Button>
      {view && <div className="watch-preview" ref={preview} tabIndex={-1} role="group" aria-label="Source preview">
        <strong>{view.title || "Title needed"}</strong>
        <small>{view.canonical_url}</small>
        {view.remote && <span>Existing watch · {view.remote.watch_id} · {view.remote.enabled ? "Active" : "Paused"}</span>}
        {view.issue && <p className="watch-warning" role="status">{watchIssue(view.issue)}</p>}
        {view.bound && <span>{view.link?.desired === "detached" ? "Disconnected" : view.link ? "Watch linked" : "Saved locally"} · {view.source_id}</span>}
        {!view.title && <p>Enter a title above and preview again.</p>}
        {view.work_id && <a href={"/works/" + encodeURIComponent(view.work_id)}>Open work</a>}
        {candidates && <>
          <strong>Possible title matches</strong>
          <MatchChoices ids={matchIDs} choose={target => void inspect(target)} />
          {view.match?.candidate_token && <Button onClick={() => setDistinct(true)}>Create a separate work</Button>}
        </>}
        {!saved && !candidates && !!view.title && !view.link && <>
          <span>{distinct ? "Create a separate work" : view.edition_id ? "Use the selected edition" : "Create a new web novel"}</span>
          {!view.bound && !view.edition_id && discovery.option}
          {!view.bound && <Button onClick={() => void save(false)}>Save locally</Button>}
          {!view.issue && <Button variant="primary" onClick={() => void save(true)}>
            {view.remote ? "Connect existing watch" : view.bound ? "Start monitoring" : "Save and monitor"}
          </Button>}
        </>}
        {saved && <p role="status">Source saved. Downloads remain a separate choice.</p>}
      </div>}
    </fieldset>
    {!!pending && <p role="status">{pending}</p>}
    {!!error && <p role="alert" className="form-error">{error}</p>}
  </form>;
}

export function QuickWatch() {
  return <details className="watch-panel">
    <summary>Add a Narou book</summary>
    <p className="login-hint">Preview a book link before saving it. Monitoring is optional.</p>
    <WatchForm />
  </details>;
}
