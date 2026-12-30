import { useEffect, useRef, useState } from "react";
import { ApiError } from "../api/client";
import { Badge, Button, Input } from "../ui";
import { libraryEdition, type SourceWire } from "./contentApi";
import { changeWatch, watchStatus, type WatchAction, type WatchView } from "./watchApi";
import { WatchForm, watchError, watchIssue } from "./WatchForm";

function when(value: string | null) {
  return value ? new Date(value).toLocaleString() : "Unknown";
}

// Keep the producer's retry time across local status refreshes. The
// regular next_check_at is a schedule, not the manual retry deadline.
function WatchCheck({ view, disabled, run }: { view: WatchView; disabled: boolean; run: () => void }) {
  const { link, remote, scan } = view;
  const [limit, setLimit] = useState(0);
  const announced = Date.parse(scan?.next_allowed_at ?? "") || 0;
  const until = Math.max(announced, limit);
  const [now, setNow] = useState(() => Date.now());
  useEffect(() => {
    if (announced) setLimit(previous => Math.max(previous, announced));
    setNow(Date.now());
  }, [announced]);
  useEffect(() => {
    if (until <= now) return;
    const timer = window.setTimeout(() => setNow(Date.now()), Math.min(86_400_000, Math.max(0, until - Date.now())));
    return () => window.clearTimeout(timer);
  }, [until, now]);

  if (!link?.owned) return null;
  const active = link.desired === "active" && remote?.enabled && !remote.removed_at;
  const unknown = scan?.outcome === "unknown";
  const success = scan && (scan.outcome === "ok" || scan.outcome === "baseline" || scan.outcome === "unchanged");
  return <>
    {remote?.last_checked_at && <small>Last check · {when(remote.last_checked_at)}</small>}
    {remote?.check_failed && <small className="watch-warning">The last recorded check failed.</small>}
    {!remote && scan?.last_success_at && <small>Last success · {when(scan.last_success_at)}</small>}
    {success && <span role="status">{scan.outcome === "baseline" ? "Baseline recorded" :
      scan.outcome === "unchanged" ? "No changes detected" : "New events · " + scan.events_created}</span>}
    {(remote?.catalog_complete === false || (success && scan.partial)) &&
      <small className="watch-warning">Partial catalog · missing entries are unconfirmed.</small>}
    {until > now && <small>Next manual check · {when(new Date(until).toISOString())}</small>}
    {unknown && view.issue !== "watcher_scan_unknown" && <p role="status">{watchIssue("watcher_scan_unknown")}</p>}
    {view.lost_scan && <small className="watch-warning">The last check lost its reply. Review the subscription status before starting a new check. The previous result will remain unknown.</small>}
    {active && !remote.can_scan && <small>Manual checks are unavailable on this watcher.</small>}
    <Button disabled={disabled || !active || !remote?.can_scan || until > now || unknown ||
      (!!view.issue && view.issue !== "watcher_rate_limited" && view.issue !== "watcher_scan_failed")}
      onClick={run}>{view.lost_scan && !view.issue ? "Review previous check" : "Check now"}</Button>
  </>;
}

function WatchSource({ source, reload }: { source: SourceWire; reload: number }) {
  const edition = source.edition_id;
  const code = source.source.id;
  const [view, setView] = useState<WatchView>();
  const [refresh, setRefresh] = useState(0);
  const [reading, setReading] = useState(true);
  const [writing, setWriting] = useState(false);
  const busy = reading || writing;
  const generation = useRef(0);
  const [error, setError] = useState("");
  const [draft, setDraft] = useState<string>();
  const interval = draft ?? String(view?.remote?.interval_seconds ?? "");
  const [disconnect, setDisconnect] = useState(false);
  const link = view?.link;
  const remote = view?.remote;
  const attached = link && link.desired !== "detached";

  function accept(next: WatchView) {
    if (next.edition_id !== edition || next.source_id !== code) throw new Error();
    setView(next);
    if (next.remote) setDraft(value => Number(value) === next.remote?.interval_seconds ? undefined : value);
  }

  function saved(next: WatchView) {
    accept(next);
    // Setup can overlap a status refresh in either order. Retire reads
    // issued before confirmation, including their errors and busy state.
    generation.current++;
    setReading(false);
    setError("");
  }

  useEffect(() => {
    const request = ++generation.current;
    setReading(true);
    setError("");
    setDisconnect(false);
    watchStatus(edition, code)
      .then(next => { if (generation.current === request) accept(next); })
      .catch(e => { if (generation.current === request) setError(watchError(e)); })
      .finally(() => { if (generation.current === request) setReading(false); });
    return () => { generation.current++; };
  }, [edition, code, refresh, reload]);

  async function change(action: WatchAction) {
    if (busy || !link) return;
    setWriting(true);
    setError("");
    setDisconnect(false);
    try {
      saved(await changeWatch(link, action, action === "interval" ? Number(interval) : undefined));
    } catch (e) {
      if (action === "scan" && (!(e instanceof ApiError) || !e.status || e.status >= 500 || e.status < 400)) {
        setView(previous => previous && { ...previous, scan: undefined, issue: undefined });
        setError(watchIssue("watcher_scan_unknown"));
      } else setError(watchError(e));
    } finally { setWriting(false); }
  }

  return <section className="watch-source" aria-label={"Source " + code}>
    <strong>{source.title} · {source.language}</strong>
    <small>Narou · {code}</small>
    {busy && <span role="status">Updating watch…</span>}
    {error && <p className="form-error" role="alert">{error}</p>}
    {view?.issue && <p role="status" className="watch-warning">{watchIssue(view.issue)}</p>}
    {view && !link && <>
      <span>Saved locally</span>
      <details>
        <summary>Set up monitoring</summary>
        <WatchForm edition={edition} initialTitle={source.title} initialURL={view.canonical_url} onSaved={saved} />
      </details>
    </>}
    {link && <><span>{link.owned ? "Managed here" : "Managed in Release Watcher"} · {link.watch_id}</span>
      {attached ? <>
        <span>Requested · {link.desired}</span>
        <Badge tone={!remote || remote.removed_at ? "warning" : remote.enabled ? "success" : "neutral"}>Watcher · {remote ? (remote.removed_at ? "removed" : remote.enabled ? "active" : "paused") : "unknown"}</Badge>
        {remote && <>
          <small>Last success · {when(remote.last_success_at)}</small>
          {remote.enabled && <small>Next check · {when(remote.next_check_at)}</small>}
          <small>Checks every {remote.interval_seconds} seconds</small>
        </>}
        <WatchCheck view={view} disabled={busy || !!error} run={() => void change("scan")} />
        {link.owned && remote && !remote.removed_at && !error && <>
          <form className="watch-actions" onSubmit={e => { e.preventDefault(); void change("interval"); }}>
            <label>Interval in seconds
              <Input type="number" min={60} max={9223372036} step={1} required disabled={busy}
                value={interval} onChange={e => setDraft(e.target.value)} />
            </label>
            <Button type="submit" disabled={busy || Number(interval) === remote.interval_seconds}>Set interval</Button>
          </form>
          <Button disabled={busy} onClick={() => void change(remote.enabled ? "pause" : "resume")}>
            {remote.enabled ? "Pause monitoring" : "Resume monitoring"}
          </Button>
        </>}
        {!disconnect ? <Button disabled={busy || !!error} onClick={() => setDisconnect(true)}>Disconnect</Button> :
          <div>
            <p>Stop local updates and automatic downloads? Saved chapters, translations and the remote watch will stay intact.</p>
            <div className="watch-actions">
              <Button disabled={busy} variant="danger" onClick={() => void change("disconnect")}>Confirm disconnect</Button>
              <Button disabled={busy} onClick={() => setDisconnect(false)}>Cancel</Button>
            </div>
          </div>}
      </> : <>
        <span>Disconnected · content retained</span>
        <Button disabled={busy || !!error} onClick={() => void change("reconnect")}>Reconnect watch</Button>
      </>}
    </>}
    <Button disabled={busy} onClick={() => setRefresh(n => n + 1)}>Refresh status</Button>
  </section>;
}

// Only opening the panel contacts the watch service. Edition keys prevent
// delayed results from a previous work becoming selectable on another one.
export function WatchSources({ edition, title }: { edition: string; title: string }) {
  const [opened, setOpened] = useState(false);
  const [formID, setFormID] = useState(0);
  const [keepSetup, setKeepSetup] = useState(false);
  const [list, setList] = useState<SourceWire[]>();
  const [error, setError] = useState("");
  const [refresh, setRefresh] = useState(0);
  useEffect(() => {
    if (!opened) return;
    let live = true;
    setError("");
    libraryEdition(edition).then(res => {
      if (res.edition.id !== edition) throw new Error();
      if (live) setList(res.sources.map(row => row.source)
        .filter(row => row.edition_id === edition && row.source.provider === "narou"));
    }).catch(e => { if (live) setError(watchError(e)); });
    return () => { live = false; };
  }, [opened, refresh, edition]);

  return <details className="watch-panel" onToggle={e => { if (e.currentTarget.open) setOpened(true); }}>
    <summary>Sources and monitoring</summary>
    {opened && <>
      {error && <div>
        <p role="alert" className="form-error">{error}</p>
        <Button onClick={() => setRefresh(n => n + 1)}>Retry sources</Button>
      </div>}
      {!error && list === undefined && <p role="status">Loading sources…</p>}
      {list && <>
        {!error && !keepSetup && list.length === 0 && <p>No Narou sources connected.</p>}
        {list.map(source => <WatchSource key={source.source_id} reload={refresh} source={source} />)}
        <details open={list.length === 0 || keepSetup}>
          <summary>Connect a Narou source</summary>
          <WatchForm key={formID} edition={edition} initialTitle={title} onSaved={next => {
            setKeepSetup(!!next.issue);
            if (!next.issue) setFormID(n => n + 1);
            setRefresh(n => n + 1);
          }} />
        </details>
      </>}
    </>}
  </details>;
}
