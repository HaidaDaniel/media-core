import { useEffect, useRef, useState } from "react";
import { ApiError } from "../api/client";
import { downloadPlan, type DownloadPlan, type Paging } from "./downloadApi";

export function downloadError(error: unknown) {
  if (error instanceof ApiError) {
    if (error.isUnauthorized) return "Your session expired. Sign in again to manage downloads.";
    if (error.code === "not_found") return "This source is unavailable for the selected edition. Check the source link.";
    if (error.code === "revision_conflict" || error.isConflict)
      return "The catalog or queue changed. Review the latest status before trying again.";
    if (error.code === "not_ready") return "Downloads are on hold. Check monitoring and the download policy.";
    if (error.code === "invalid_argument") return "This selection is no longer available. Refresh the chapter list.";
  }
  return "Download status unavailable. Check the connection and refresh.";
}

// Only one read at a time. Replacing a page, entering confirmation,
// hiding the tab or leaving the source retires both timers and replies.
const pauses = [4, 8, 15, 30, 30];
export function useDownloadStatus(edition: string, code: string, suspended: boolean,
  onRevision: (revision: string | undefined) => void) {
  const [paging, setPaging] = useState<Paging>({ page: 1 });
  const [plan, setPlan] = useState<DownloadPlan>();
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [polling, setPolling] = useState(false);
  const notify = useRef(onRevision);
  notify.current = onRevision;
  useEffect(() => {
    if (suspended) return;
    let poll: number | undefined, deadline: number | undefined;
    let controller: AbortController | undefined;
    let count = 0;
    function retire() {
      controller?.abort();
      controller = undefined;
      window.clearTimeout(deadline);
      window.clearTimeout(poll);
    }
    async function load() {
      retire();
      if (document.visibilityState === "hidden") return;
      const request = new AbortController();
      controller = request;
      setLoading(true);
      setPolling(false);
      deadline = window.setTimeout(() => request.abort(), 20_000);
      try {
        const next = await downloadPlan(edition, code, paging, request.signal);
        if (request !== controller) return;
        if (request.signal.aborted) throw new Error();
        setPlan(next);
        setError("");
        notify.current(next.revision);
        const pending = (next.state === "ready" && (next.active > 0 ||
          next.jobs.some(j => j.status === "running" || j.reason === "recovery_pending"))) ||
          next.state === "awaiting_inventory" || next.state === "sync_pending";
        if (pending && count < pauses.length) {
          setPolling(true);
          poll = window.setTimeout(() => void load(), pauses[count++] * 1000);
        }
      } catch (e) {
        if (request === controller) {
          setPlan(undefined);
          setError(downloadError(e));
        }
      } finally {
        if (request === controller) {
          window.clearTimeout(deadline);
          setLoading(false);
        }
      }
    }
    function visibility() {
      if (document.visibilityState === "hidden") {
        retire();
        setPolling(false);
        setLoading(true);
      } else {
        void load();
      }
    }
    document.addEventListener("visibilitychange", visibility);
    void load();
    return () => {
      document.removeEventListener("visibilitychange", visibility);
      retire();
    };
  }, [edition, code, paging, suspended]);

  function show(next: Paging = { page: 1 }) {
    setLoading(true);
    setError("");
    setPaging({ ...next });
  }
  return { plan, error, loading, polling, paging, show };
}
