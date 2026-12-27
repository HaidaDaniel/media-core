import { useEffect, useRef, useState } from "react";
import { ApiError, newRequestID } from "../api/client";
import { Badge, Button, Dialog } from "../ui";
import { createDownloadJob, setPolicy, type SourceViewWire } from "./contentApi";
import { downloadPlan, requestDownloads, type CatalogState, type DownloadIntent, type DownloadMode } from "./downloadApi";
import { DownloadHistory, when } from "./DownloadHistory";
import { DownloadSelector, preview, type Selection } from "./DownloadSelector";
import { downloadError, useDownloadStatus } from "./downloadStatus";
import "./Downloads.css";

const states: Record<CatalogState, string> = {
  ready: "Confirmed catalog",
  unlinked: "No confirmed catalog. Connect monitoring from the book to discover new chapters.",
  unbound: "Source link needs confirmation. Check the book’s monitoring settings.",
  detached: "Monitoring disconnected. Local copies are retained.",
  paused: "Downloads on hold. Check local policy and monitoring.",
  unavailable: "The source is unavailable. Local copies are retained.",
  quarantined: "Conflicting source events. An operator needs to reconcile the catalog.",
  awaiting_inventory: "Waiting for the first complete catalog. No chapter numbers inferred.",
  sync_pending: "Catalog update in progress. Wait for a complete inventory.",
};

type Props = { view: SourceViewWire; onRevision: (revision?: string) => void };

export function Downloads({ view, onRevision }: Props) {
  const { edition_id: edition, source: { id: code } } = view.source;
  const [offer, setOffer] = useState<DownloadIntent>();
  const [uncertain, setUncertain] = useState(false);
  const [writing, setWriting] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const lock = useRef<AbortController | null>(null);
  useEffect(() => () => lock.current?.abort(), []);
  const { plan, error: readError, loading, polling, paging, show } =
    useDownloadStatus(edition, code, !!offer || writing, onRevision);

  function choose(selection: Selection) {
    if (loading || lock.current || !plan?.plan_id || plan.state !== "ready") return;
    setError("");
    setNotice("");
    setUncertain(false);
    setOffer({ ...selection, plan_id: plan.plan_id, confirm: true, intent_id: newRequestID() });
  }
  function cancel() {
    if (lock.current) return;
    if (uncertain) setError("Last request unconfirmed. Check download history before making another request.");
    setOffer(undefined);
    setUncertain(false);
  }

  // Keep the confirmed intent intact through an ambiguous response.
  // Reopening a new preview is a separate, deliberate request.
  async function write(intent: DownloadIntent | { mode: DownloadMode; enabled: boolean }) {
    if (lock.current || !plan) return;
    const request = new AbortController();
    lock.current = request;
    const timer = window.setTimeout(() => request.abort(), 30_000);
    setWriting(true);
    setError("");
    setNotice("");
    try {
      if ("action" in intent) {
        const r = await requestDownloads(edition, code, intent, request.signal);
        setNotice(`Queued ${r.queued} chapter(s) in ${r.jobs.length} job(s). Already active ${r.active} · Kept ${r.present} · Unavailable ${r.unavailable}.`);
      } else {
        // Policies are a full replacement. Detect a pause or mode change
        // saved on another device before sending the owner's new choice.
        const fresh = await downloadPlan(edition, code, { page: 1 }, request.signal);
        if (request.signal.aborted) throw new Error();
        if (fresh.policy.enabled !== plan.policy.enabled || fresh.policy.mode !== plan.policy.mode ||
          fresh.state !== plan.state) {
          setError("The download policy or source changed. Review the latest status.");
          show();
          return;
        }
        const policy = await setPolicy({ provider: "narou", source_id: code, ...intent }, request.signal);
        if (policy.source_id !== code || policy.provider !== "narou" || policy.mode !== intent.mode || policy.enabled !== intent.enabled) {
          throw new Error();
        }
        setNotice(!policy.enabled ? "Downloads paused. Monitoring is unchanged." :
          policy.mode === "automatic" ? "Automatic download policy enabled" : "Manual download policy enabled");
      }
    } catch (e) {
      if ("action" in intent && (!(e instanceof ApiError) || e.status === 0 || e.status >= 500 || e.status < 400)) {
        setUncertain(true);
        return;
      }
      setError("action" in intent ? downloadError(e) : "Policy change unconfirmed. Check the current policy before trying again.");
    } finally {
      window.clearTimeout(timer);
      lock.current = null;
      setWriting(false);
    }
    setOffer(undefined);
    setUncertain(false);
    show();
  }

  const mode = plan?.policy.mode;
  const enabled = plan?.policy.enabled;
  const busy = loading || writing || !!offer;
  const inactiveLink = plan?.state === "unbound" || plan?.state === "detached" || plan?.state === "quarantined";

  return <section className="downloads" aria-label="Original downloads">
    <div className="download-line">
      <h3>Original downloads</h3>
      <Button size="sm" onClick={() => { setError(""); setNotice(""); show(); }} disabled={busy}>Refresh status</Button>
    </div>
    {readError && <p className="form-error" role="alert">{readError}</p>}
    {error && <p className="form-error" role="alert">{error}</p>}
    {notice && <p role="status" className="content-notice">{notice}</p>}
    {!plan && loading && <p role="status">Loading download status…</p>}
    {plan && <>
      <div className="download-line">
        {plan.state === "ready" ? <Badge tone="success">{states.ready}</Badge> :
          <p role="status">{states[plan.state] ?? "Catalog unavailable"}</p>}
        {plan.observed_at && <small>Last full inventory · {when(plan.observed_at)}</small>}
        {polling && <small>Checking for progress…</small>}
      </div>
      <div className="download-stats">
        {([["Available", plan.available], ["Local", plan.local], ["Missing", plan.missing],
          ["Changed", plan.changed], ["Queued or running", plan.active], ["Unavailable", plan.removed]] as const)
          .map(([name, n]) => <div key={name}><strong>{name === "Local" || plan.state === "ready" ? n : "—"}</strong> {name}</div>)}
      </div>
      <div className="download-line">
        <strong>Policy · {enabled ? mode : "paused"}</strong>
        {enabled && !inactiveLink && <Button size="sm" disabled={busy}
          onClick={() => void write({ mode: mode === "manual" ? "automatic" : "manual", enabled: true })}>
          {mode === "automatic" ? "Switch to manual" : "Enable automatic downloads"}</Button>}
        {(enabled || !inactiveLink) && <Button size="sm" disabled={busy}
          onClick={() => void write({ mode: plan.policy.mode, enabled: !enabled })}>
          {enabled ? "Pause downloads" : "Resume downloads"}</Button>}
      </div>
      <small>{enabled ? "Automatic mode queues new or changed originals after a complete baseline. A configured worker processes queued jobs." :
        "Local pause holds new work. Monitoring and published originals are unaffected. Resume in " + mode + " mode."}</small>
      {plan.state === "ready" && plan.plan_id && <DownloadSelector key={plan.plan_id}
        plan={plan} disabled={busy} choose={choose} changePage={page => show({ ...paging, page })} />}
      {plan.state === "unlinked" && enabled && plan.revision === view.source.current_revision &&
        <LocalRefresh key={plan.revision} view={view} disabled={busy} onDone={() => show()} />}
      <DownloadHistory plan={plan} busy={busy} paging={paging} show={show} retry={job => {
        if (job.failure_id) choose({ action: "retry", job_id: job.id, failure_id: job.failure_id });
      }} />
      {offer && <Dialog open onClose={cancel} title="Confirm download" footer={<>
        <Button disabled={writing} onClick={cancel}>Cancel</Button>
        <Button variant="primary" disabled={writing} onClick={() => void write(offer)}>
          {writing ? "Sending…" : uncertain ? "Retry same request" : "Confirm download"}</Button>
      </>}>
        <div className="download-confirm">
          <strong>{view.source.title} · narou/{code}</strong>
          <div>{preview(plan, offer)}</div>
          <small>This adds work to the queue. Published revisions stay available.</small>
          {uncertain && <p className="form-error" role="alert">No receipt received. Retry this same request to check the outcome safely.</p>}
        </div>
      </Dialog>}
    </>}
  </section>;
}

// Preserve the existing inventory-only action for sources without a
// watch. A failed plan request never falls back to this path.
export function LocalRefresh({ view, disabled, onDone }: { view: SourceViewWire; disabled: boolean; onDone?: () => void }) {
  const { provider, id } = view.source.source;
  const chapters = view.current_inventory?.chapters ?? [];
  const [open, setOpen] = useState(false);
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");
  const [sending, setSending] = useState(false);
  const lock = useRef(false);

  async function confirm() {
    if (disabled || lock.current || !chapters.length) return;
    lock.current = true;
    setSending(true);
    setError("");
    setNotice("");
    try {
      if (provider === "narou") {
        const current = await downloadPlan(view.source.edition_id, id, { page: 1 }, AbortSignal.timeout(20_000));
        if (current.state !== "unlinked" || !current.policy.enabled || current.revision !== view.source.current_revision) {
          setError("Source changed. Review the current status before updating.");
          onDone?.();
          return;
        }
      }
      const job = await createDownloadJob({ provider, source_id: id, missing_chapters: [],
        refresh_chapters: chapters.map(c => c.number), remove_chapters: [], trigger: "manual", max_attempts: 3 });
      setNotice(`Download job ${job.id} created (${job.status})`);
      onDone?.();
    } catch (e) {
      setError(downloadError(e));
    } finally {
      lock.current = false;
      setSending(false);
      setOpen(false);
    }
  }
  return <>
    <Button size="sm" disabled={disabled || !chapters.length || sending} onClick={() => setOpen(true)}>Request download update</Button>
    {notice && <p className="content-notice" role="status">{notice}</p>}
    {error && <p className="form-error" role="alert">{error}</p>}
    <Dialog open={open} onClose={() => { if (!lock.current) setOpen(false); }} title="Update local chapters"
      footer={<Button disabled={disabled || sending} onClick={() => void confirm()}>Confirm update</Button>}>
      Request an update of the {chapters.length} existing chapter(s) of {provider}/{id}. No new chapters will be requested.
    </Dialog>
  </>;
}
