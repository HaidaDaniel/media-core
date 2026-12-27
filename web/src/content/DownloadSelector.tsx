import { useState } from "react";
import { Button, Select } from "../ui";
import type { ChapterOffer, DownloadPlan } from "./downloadApi";

export type Selection =
  | { action: "all" | "missing" }
  | { action: "selected" | "refresh"; chapters: number[] }
  | { action: "retry"; job_id: string; failure_id: string };

export function chapterState(c: ChapterOffer) {
  if (c.removed) return c.local ? "Unavailable · local copy kept" : "Unavailable";
  if (c.active) return c.local ? "Queued or running · local copy kept" : "Queued or running";
  if (c.changed) return "Changed at source";
  return c.local ? "Local copy" : "Missing";
}

export function preview(plan: DownloadPlan, selection: Selection) {
  if (selection.action === "retry") {
    const job = plan.jobs.find(j => j.id === selection.job_id);
    return <>Retry outstanding chapters from job {selection.job_id} (up to {job?.count}).
      Verified copies, active chapters and unavailable chapters are skipped.</>;
  }
  if (selection.action === "selected" || selection.action === "refresh") {
    return <>{selection.action === "refresh" ? "Fetch these originals again" : "Download selected chapters"} · {selection.chapters.length}
      <p>Chapters {selection.chapters.join(", ")}</p></>;
  }
  const all = selection.action === "all";
  const numbers = plan.chapters.filter(c => !c.active && !c.removed && (!c.local || (all && c.changed))).map(c => c.number);
  return <>{all ? "All missing and changed chapters" : "Missing chapters only"} · {plan.missing + (all ? plan.changed : 0)} across {plan.pages} page(s).
    {numbers.length > 0 && <p>{plan.pages > 1 ? "On this page" : "Chapters"} · {numbers.join(", ")}</p>}
    <p>Missing {plan.missing} · Changed {all ? plan.changed : 0}</p>
    <p>Excluded · {plan.active} queued or running · {plan.removed} unavailable. Current copies will be kept.</p>
  </>;
}

interface Props {
  plan: DownloadPlan;
  disabled: boolean;
  changePage: (page: number) => void;
  choose: (selection: Selection) => void;
}

// The parent keys the selector by the confirmed plan. Paging preserves
// explicit numbers, while a different catalog or active set invalidates them.
export function DownloadSelector({ plan, disabled, changePage, choose }: Props) {
  const [selected, setSelected] = useState<number[]>([]);
  const [refresh, setRefresh] = useState(false);

  return <>
    <div className="download-line">
      <Button size="sm" variant="primary" disabled={disabled || plan.missing === 0}
        onClick={() => choose({ action: "missing" })}>Download missing</Button>
      <Button size="sm" disabled={disabled || plan.missing + plan.changed === 0}
        onClick={() => choose({ action: "all" })}>Download all updates</Button>
    </div>
    {plan.available === 0 && <p>This catalog has no available chapters.</p>}
    {plan.available > 0 && plan.missing + plan.changed === 0 &&
      <p>{plan.active ? "All available chapters are local, queued or running." : "All available chapters are up to date."}</p>}
    {plan.chapters.length > 0 && <details>
      <summary>Choose chapters · {plan.page} / {plan.pages}</summary>
      <label>Selection
        <Select disabled={disabled} value={refresh ? "refresh" : "selected"} onChange={e => {
          setRefresh(e.target.value === "refresh");
          setSelected([]);
        }}>
          <option value="selected">Missing or changed</option>
          <option value="refresh">Refresh local copies</option>
        </Select>
      </label>
      <div className="download-chapters">
        {plan.chapters.map(c => {
          const checked = selected.includes(c.number);
          const eligible = !c.active && !c.removed && (refresh ? c.local : !c.local || c.changed);
          return <label key={c.number}>
            <input type="checkbox" aria-label={"Chapter " + c.number + " · " + chapterState(c)}
              checked={checked} disabled={disabled || !eligible || (!checked && selected.length >= 500)}
              onChange={e => setSelected(e.target.checked ? [...selected, c.number] : selected.filter(n => n !== c.number))} />
            <span>{c.number}</span><small>{chapterState(c)}</small>
          </label>;
        })}
      </div>
      <div className="download-line">
        {plan.page > 1 && <Button size="sm" disabled={disabled} onClick={() => changePage(plan.page - 1)}>Previous chapters</Button>}
        {plan.page < plan.pages && <Button size="sm" disabled={disabled} onClick={() => changePage(plan.page + 1)}>Next chapters</Button>}
      </div>
      <div className="download-line">
        <Button size="sm" disabled={disabled || !selected.length}
          onClick={() => choose({ action: refresh ? "refresh" : "selected", chapters: selected })}>
          {refresh ? "Refresh selected" : "Download selected"}</Button>
        <span>{selected.length} / 500 selected</span>
        {!!selected.length && <Button size="sm" disabled={disabled} onClick={() => setSelected([])}>Clear selection</Button>}
      </div>
    </details>}
  </>;
}
