import { Badge, Button } from "../ui";
import type { DownloadBatch, DownloadPlan, Paging } from "./downloadApi";

export function when(stamp: string) {
  return Number.isFinite(Date.parse(stamp)) ? new Date(stamp).toLocaleString() : "Time unavailable";
}

function reason(code?: string) {
  switch (code) {
    case "recovery_pending": return "Waiting for the worker to recover an interrupted attempt.";
    case "retried": return "A separate retry has been requested.";
    case "integrity_review": return "The stored copy needs an integrity check. Ask the operator to verify it.";
    case "superseded": return "Superseded by a newer source or catalog.";
    case "attempt_failed": return "Last attempt failed. The job is waiting for another attempt.";
    case "failed": return "Download failed. Check the source and worker before retrying.";
    default: return "";
  }
}

interface Props {
  plan: DownloadPlan;
  busy: boolean;
  paging: Paging;
  show: (next: Paging) => void;
  retry: (job: DownloadBatch) => void;
}

export function DownloadHistory({ plan, busy, paging, show, retry }: Props) {
  return <div className="download-history">
    <h4>Download history</h4>
    {plan.jobs.length === 0 && <p className="content-hint">No downloads requested yet.</p>}
    {plan.jobs.map(job => <div className="download-batch" key={job.id}>
      <div className="download-line">
        <Badge tone={job.status === "failed" ? "warning" : job.status === "completed" ? "success" : "info"}>
          {job.reason === "recovery_pending" ? "Awaiting recovery" : job.status}
        </Badge>
        <span>{job.count} chapter(s) · Attempts {job.attempts}/{job.max_attempts}</span>
        {job.failure_id && <Button size="sm" disabled={busy || plan.state !== "ready"}
          onClick={() => retry(job)} aria-label={"Retry job " + job.id}>Retry</Button>}
      </div>
      <small>Job {job.id} · {when(job.created_at)}</small>
      {job.published_revision && <small>Published revision {job.published_revision}</small>}
      {job.reason && <p>{reason(job.reason)}</p>}
    </div>)}
    <div className="download-line">
      {paging.jobs_before && <Button size="sm" disabled={busy}
        onClick={() => show({ ...paging, jobs_before: undefined })}>Latest jobs</Button>}
      {plan.next_jobs && <Button size="sm" disabled={busy}
        onClick={() => show({ ...paging, jobs_before: plan.next_jobs })}>Older jobs</Button>}
    </div>
    <details>
      <summary>Worker attempts{plan.runs[0] ? " · " + plan.runs[0].status : ""}</summary>
      {plan.runs.length === 0 && <p className="content-hint">No recorded attempts.</p>}
      {plan.runs.map(run => <div className="download-batch" key={run.id}>
        <span>Attempt {run.attempt} · {run.status}</span>
        <small>Job {run.job_id}</small>
        <small>{when(run.started_at)}{run.finished_at && " – " + when(run.finished_at)}</small>
      </div>)}
      <div className="download-line">
        {paging.runs_before && <Button size="sm" disabled={busy}
          onClick={() => show({ ...paging, runs_before: undefined })}>Latest attempts</Button>}
        {plan.next_runs && <Button size="sm" disabled={busy}
          onClick={() => show({ ...paging, runs_before: plan.next_runs })}>Older attempts</Button>}
      </div>
    </details>
  </div>;
}
