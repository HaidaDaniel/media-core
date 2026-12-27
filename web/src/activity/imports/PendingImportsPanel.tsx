// The pending-imports control mounted in the recent-activity screen (task
// 0043). It lists the bounded queue of imported events with no active binding
// and offers the explicit bind: a publication is mapped to an edition by id,
// never inferred from a title. A bind that collides with a different active
// edition is a distinguishable conflict (use rebind to correct it); the prior
// queue stays visible beside the error. When the integration read is
// unavailable the control degrades to a note rather than an error state, so
// the library still works without Release Watcher.
import { useRef, useState } from "react";
import { Button } from "../../ui";
import { identityLabel, ReleasePages, useReleasePage } from "../../work/releases/ReleasePage";
import type { JSX } from "react";
import { ApiError } from "../../api/client";
import {
  bindRelease,
  listPendingImports,
  type PendingImportWire,
} from "../../api/releases";

const LIMIT = 50;

function pendingPage(cursor?: string) {
  return cursor ? listPendingImports(LIMIT, cursor) : listPendingImports(LIMIT);
}

// A one-line summary of the producer's release fields; absent fields are
// omitted, never invented, and counts are shown exactly as the producer sent
// them (never summed).
function releaseSummary(item: PendingImportWire): string {
  const parts: string[] = [];
  if (item.release_number !== null && item.release_number !== undefined) {
    parts.push(`#${item.release_number}`);
  }
  if (item.release_title) {
    parts.push(item.release_title);
  }
  if (item.count_delta !== null && item.count_delta !== undefined) {
    parts.push(`Δ${item.count_delta}`);
  }
  if (item.current_count !== null && item.current_count !== undefined) {
    parts.push(`count ${item.current_count}`);
  }
  return parts.join(" · ");
}

export function PendingImportsPanel({ onBound }: { onBound?: () => void }): JSX.Element {
  const pages = useReleasePage(pendingPage);
  const { page, error } = pages;
  const [busy, setBusy] = useState(false);
  const writing = useRef(false);
  const [failure, setFailure] = useState<{ id: string; message: string }>();

  async function bind(item: PendingImportWire, editionId: string) {
    if (writing.current || !item.publication_id?.trim() || !item.namespace?.trim()) return;
    const edition = editionId.trim();
    if (!edition) {
      setFailure({ id: item.id, message: "Enter the edition id." });
      return;
    }
    writing.current = true;
    setBusy(true);
    setFailure(undefined);
    try {
      // Preserve the default producer shorthand used by Activity since
      // 0043. The API client always includes the actual namespace on wire.
      await bindRelease({
        ...(item.namespace === "release-watcher" ? {} : { namespace: item.namespace }),
        publicationId: item.publication_id, editionId: edition,
      });
      pages.reset();
      onBound?.();
    } catch (err) {
      setFailure({ id: item.id, message: err instanceof ApiError ? err.message : "Could not confirm binding. Reload before retrying." });
    } finally {
      writing.current = false;
      setBusy(false);
    }
  }

  return (
    <div className="activity-imports">
      <h3>Pending imports</h3>
      {error ? (
        <p className="login-hint" role="status">
          Import history is unavailable: {error}{" "}
          <Button onClick={pages.retry}>Reload</Button>
        </p>
      ) : !page ? (
        <p role="status">Loading pending imports…</p>
      ) : (
        <>
          <p className="library-count" role="status">
            {page.total} {page.total === 1 ? "pending import" : "pending imports"}
          </p>
          {page.items.length === 0 ? (
            <p className="library-loading">{page.total ? "No more pending imports on this page." : "Nothing is waiting to be bound."}</p>
          ) : (
            <ul className="library-list">
              {page.items.map(item => (
                <li key={item.id} className="work-card">
                  <span className="work-badge work-badge-imported">{item.event_type.replace(/_/g, " ")}</span>
                  <span>Producer · <bdi>{identityLabel(item.namespace || "")}</bdi></span>
                  <bdi>{identityLabel(item.publication_id?.trim() ? item.publication_id : item.event_id)}</bdi>
                  {releaseSummary(item) && <span>{releaseSummary(item)}</span>}
                  {item.source_time && <span className="login-hint">source {item.source_time}</span>}
                  {!item.publication_id?.trim() ? (
                    <span className="login-hint">no publication id; cannot be bound</span>
                  ) : !item.namespace?.trim() ? (
                    <span className="login-hint">Missing producer. Binding unavailable.</span>
                  ) : (
                    <form className="library-toolbar" onSubmit={e => {
                      e.preventDefault();
                      void bind(item, String(new FormData(e.currentTarget).get("edition") ?? ""));
                    }}>
                      <label className="library-field">
                        <span>Edition id</span>
                        <input name="edition" disabled={busy} />
                      </label>
                      <Button type="submit" disabled={busy}>Bind</Button>
                    </form>
                  )}
                  {failure?.id === item.id && <p className="library-error" role="alert">{failure.message}</p>}
                </li>
              ))}
            </ul>
          )}
        </>
      )}
      <ReleasePages name="imports" pages={pages} disabled={busy || (!page && !error)} />
    </div>
  );
}
