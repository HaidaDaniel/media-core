import { useCallback, useEffect, useState } from "react";
import { listReleases, type ReleaseProjectionWire } from "../../api/releases";
import { Button } from "../../ui";
import { identityLabel, ReleasePages, useReleasePage } from "./ReleasePage";
import { ReleaseCorrection, projectionChanged, type Correction } from "./ReleaseCorrection";

const LIMIT = 50;

// A one-line summary of the producer's release fields; absent fields are
// omitted, never invented, and counts are shown exactly as sent (never
// summed).
function releaseSummary(item: ReleaseProjectionWire): string {
  const parts: string[] = [];
  if (item.release_number) {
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

function formatInstant(iso: string): string {
  const date = new Date(iso);
  return Number.isNaN(date.getTime()) ? iso : date.toLocaleString();
}

export function ReleasesPanel({ editionId }: { editionId: string }) {
  return <EditionReleases key={editionId} editionId={editionId} />;
}

function EditionReleases({ editionId }: { editionId: string }) {
  const load = useCallback((cursor?: string) =>
    cursor ? listReleases(editionId, LIMIT, cursor) : listReleases(editionId, LIMIT), [editionId]);
  const pages = useReleasePage(load);
  const { page, error, reset } = pages;
  const [offer, setOffer] = useState<Correction>();
  const [notice, setNotice] = useState("");

  useEffect(() => {
    function changed(event: Event) {
      const { from, to } = (event as CustomEvent<{ from: string; to?: string }>).detail;
      if (editionId !== from && editionId !== to) return;
      setNotice(to ? "Releases rebound to edition " + to + "." : "Binding revoked. Releases returned to pending imports.");
      setOffer(undefined);
      reset();
    }
    window.addEventListener(projectionChanged, changed);
    return () => window.removeEventListener(projectionChanged, changed);
  }, [editionId, reset]);

  // Every event keeps its label. Offer correction only once per distinct
  // producer and publication on the current page.
  const shown = new Set<string>();
  return (
    <div className="work-releases">
      <h4>Releases</h4>
      {notice && <p role="status">{notice}</p>}
      {error ? (
        <p className="login-hint" role="status">
          Release history is unavailable: {error}{" "}
          <Button onClick={pages.retry}>Reload</Button>
        </p>
      ) : !page ? (
        <p className="library-loading" role="status">Loading releases…</p>
      ) : page.items.length === 0 ? (
        <p className="login-hint">{page.total ? "No more releases on this page." : "No imported releases are bound to this edition."}</p>
      ) : (
        <>
          <p className="library-count">{page.total} {page.total === 1 ? "release" : "releases"}</p>
          <ul className="library-list">
            {page.items.map(item => {
              const { publication_id: publicationId, namespace } = item;
              const key = JSON.stringify([namespace, publicationId]);
              const canChange = item.edition_id === editionId && namespace?.trim() &&
                publicationId?.trim() && !shown.has(key);
              if (canChange) shown.add(key);
              return (
                <li key={JSON.stringify([namespace, item.event_id])} className="work-edition">
                  <span className="work-badge work-badge-imported">{item.event_type.replace(/_/g, " ")}</span>
                  <span>{releaseSummary(item)}</span>
                  <span className="login-hint">Producer · <bdi>{identityLabel(namespace || "")}</bdi></span>
                  <span className="login-hint">from {identityLabel(publicationId || item.event_id)}</span>
                  {item.source_time && <span className="login-hint">observed {formatInstant(item.source_time)}</span>}
                  <span className="login-hint">imported {formatInstant(item.created_at)}</span>
                  {canChange && publicationId && <>
                    <Button size="sm" onClick={() => setOffer({ namespace, publicationId, edition: editionId, action: "rebind" })}>Rebind</Button>
                    <Button size="sm" onClick={() => setOffer({ namespace, publicationId, edition: editionId, action: "revoke" })}>Revoke</Button>
                  </>}
                </li>
              );
            })}
          </ul>
        </>
      )}
      <ReleasePages name="releases" pages={pages} disabled={!!offer || (!page && !error)} />
      {page && page.total > 0 && <Button size="sm" disabled={!!offer}
        onClick={() => { setNotice(""); reset(); }}>Refresh releases</Button>}
      {offer && <ReleaseCorrection offer={offer} close={() => setOffer(undefined)} />}
    </div>
  );
}
