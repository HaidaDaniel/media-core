// Explicit cover picker. Search happens only when the user presses the
// search button; the payload is bounded to one title, one kind and a small
// number of short alternatives/references. A confident single result is a
// dismissible suggestion, several results are user choices, none leaves a
// neutral fallback. Nothing is auto-selected and a failed search only shows
// an error inside this dialog — it never blocks record creation.
import { useEffect, useRef, useState } from "react";
import type { JSX } from "react";
import { ApiError } from "../api/client";
import { useNotify } from "../ui/Notifications";
import { Badge, Button, Dialog, Input, Select } from "../ui";
import {
  previewTokenFromImageUrl,
  searchArtwork,
  selectArtwork,
  type ArtworkCandidate,
  type ArtworkView,
} from "./artworkApi";
import { CoverImage } from "./CoverImage";

const MAX_TEXT = 200;
const MAX_LIST = 5;

export interface CoverPickerProps {
  open: boolean;
  onClose: () => void;
  title: string;
  kind: string;
  editionKinds?: string[];
  alternatives?: string[];
  references?: string[];
  // When a saved record exists, a selection writes through selectArtwork.
  workId?: string | null;
  editionId?: string | null;
  // Pre-create mode: the caller keeps the chosen candidate until its work
  // exists; no artwork record is written from this dialog.
  onSelected?: (artwork: ArtworkView) => void;
  onPick?: (candidate: ArtworkCandidate) => void;
}

type Status = "idle" | "searching" | "ready" | "error";

function errorMessage(err: unknown): string {
  return err instanceof ApiError ? err.message : "cover search failed; try again";
}

function bounded(values: string[] | undefined, maxLength: number): string[] {
  return (values ?? [])
    .filter((value) => value.trim() !== "")
    .slice(0, MAX_LIST)
    .map((value) => value.trim().slice(0, maxLength));
}

function safeSource(url: string): string | null {
  return /^https?:\/\//i.test(url) ? url : null;
}

export function CoverPicker({
  open,
  onClose,
  title,
  kind,
  editionKinds,
  alternatives,
  references,
  workId = null,
  editionId = null,
  onSelected,
  onPick,
}: CoverPickerProps): JSX.Element {
  const notify = useNotify();
  const [query, setQuery] = useState(title);
  const [medium, setMedium] = useState(kind);
  const kinds = [...new Set(editionKinds ?? [kind])].filter(Boolean);
  const searchKinds = kinds.length ? kinds : ["anime", "manga", "book"];
  const names = [...new Set([title, ...(alternatives ?? [])].map((value) => value.trim()))];
  const aliases = [...new Set(bounded(names.filter((name) => name !== query.trim()), MAX_TEXT))];
  const [status, setStatus] = useState<Status>("idle");
  const [candidates, setCandidates] = useState<ArtworkCandidate[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [showList, setShowList] = useState(false);
  const [replace, setReplace] = useState(false);
  const [saving, setSaving] = useState(false);
  const abortRef = useRef<AbortController | null>(null);

  useEffect(() => {
    abortRef.current?.abort();
    abortRef.current = null;
    if (!open) return;
    setQuery(title.slice(0, MAX_TEXT));
    setMedium(kind);
    resetResults();
    setSaving(false);
    return () => {
      abortRef.current?.abort();
    };
  }, [open, title, kind, workId, editionId]);

  function resetResults(): void {
    setStatus("idle");
    setCandidates([]);
    setShowList(false);
    setError(null);
    setReplace(false);
  }

  function search(): void {
    if (query.trim() === "" || medium === "" || saving || status === "searching") return;
    abortRef.current?.abort();
    const controller = new AbortController();
    abortRef.current = controller;
    setStatus("searching");
    setError(null);
    setCandidates([]);
    setShowList(false);
    void searchArtwork({
      title: query.trim().slice(0, MAX_TEXT),
      kind: medium.trim().slice(0, 64),
      alternatives: aliases,
      references: bounded(references, MAX_TEXT),
    }, controller.signal)
      .then((result) => {
        if (controller.signal.aborted) return;
        const selectable = (result.candidates ?? []).filter(
          (candidate) => (candidate.preview_token || previewTokenFromImageUrl(candidate.image_url)) !== "",
        );
        setCandidates(selectable);
        setStatus("ready");
      })
      .catch((err: unknown) => {
        if (controller.signal.aborted || (err as { name?: string } | null)?.name === "AbortError") return;
        setError(errorMessage(err));
        setStatus("error");
      })
      .finally(() => {
        if (abortRef.current === controller) {
          abortRef.current = null;
        }
      });
  }

  async function choose(candidate: ArtworkCandidate): Promise<void> {
    setError(null);
    if (workId === null) {
      onPick?.(candidate);
      onClose();
      return;
    }
    const token = candidate.preview_token || previewTokenFromImageUrl(candidate.image_url);
    if (token === "") {
      setError("This candidate has no local preview token and cannot be selected.");
      return;
    }
    setSaving(true);
    try {
      const result = await selectArtwork({
        work_id: workId,
        edition_id: editionId,
        preview_token: token,
        replace,
      });
      notify({ tone: "success", message: "Cover saved", detail: title });
      onSelected?.(result.artwork);
      onClose();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Could not confirm the cover save. Check the record before trying again.");
    } finally {
      setSaving(false);
    }
  }

  const busy = status === "searching" || saving;
  const single = status === "ready" && candidates.length === 1 && !showList;
  const confident = single && (candidates[0]?.score ?? 0) >= 0.9;

  function candidateCard(candidate: ArtworkCandidate, key: string): JSX.Element {
    const source = safeSource(candidate.attribution_url);
    return (
      <li className="artwork-candidate" key={key}>
        <CoverImage src={candidate.image_url} label={candidate.title} className="artwork-candidate-cover" />
        <div className="artwork-candidate-meta">
          <span>{candidate.title}</span>
          <Badge>{candidate.kind}</Badge>
          <span>{candidate.provider}</span>
          {candidate.reason !== "" && <span className="login-hint">{candidate.reason}</span>}
          {source !== null && (
            <a href={source} target="_blank" rel="noopener noreferrer">
              Source
            </a>
          )}
        </div>
        <Button
          size="sm"
          variant="primary"
          disabled={saving}
          onClick={() => void choose(candidate)}
        >
          Use this cover
        </Button>
      </li>
    );
  }

  return (
    <Dialog
      open={open}
      onClose={() => { if (!saving) onClose(); }}
      title="Find a cover"
      footer={
        <>
          {saving && <span role="status">Saving cover…</span>}
          {workId !== null && (
            <label className="artwork-replace">
              <Input
                type="checkbox"
                disabled={busy}
                checked={replace}
                onChange={(event) => setReplace(event.target.checked)}
              />
              Replace an existing cover
            </label>
          )}
          <Button variant="ghost" disabled={saving} onClick={onClose}>
            Cancel
          </Button>
        </>
      }
    >
      <form onSubmit={(event) => { event.preventDefault(); search(); }}>
        <div className="cover-search-fields">
          <label className="library-field">
            <span>Search title</span>
            <Input
              value={query}
              disabled={busy}
              maxLength={MAX_TEXT}
              onChange={(event) => { setQuery(event.target.value); resetResults(); }}
            />
          </label>
          <label className="library-field">
            <span>Search medium</span>
            <Select
              value={medium}
              disabled={busy || searchKinds.length === 1}
              onChange={(event) => { setMedium(event.target.value); resetResults(); }}
            >
              {kinds.length === 0 && <option value="">Choose a medium</option>}
              {searchKinds.map((value) => <option key={value} value={value}>{value}</option>)}
            </Select>
          </label>
        </div>
        {aliases.length > 0 && (
          <div className="cover-aliases" role="group" aria-label="Other titles">
            {aliases.map((name) => (
              <Button key={name} size="sm" disabled={busy} onClick={() => { setQuery(name); resetResults(); }}>
                {name}
              </Button>
            ))}
          </div>
        )}
        <p className="login-hint">These search settings leave the catalog entry unchanged.</p>
        <Button type="submit" variant="primary" disabled={busy || !query.trim() || !medium}>
          {status === "searching" ? "Searching…" : "Search for covers"}
        </Button>
      </form>

      {error !== null && (
        <div className="library-error artwork-picker-error" role="alert">
          <p>{error}</p>
          <Button size="sm" onClick={search}>
            Try again
          </Button>
        </div>
      )}

      {status === "ready" && candidates.length === 0 && (
        <p className="artwork-notice artwork-picker-empty">
          No cover candidates found. Try a different title or spelling.
        </p>
      )}

      {status === "ready" && candidates.length > 0 && (
        <div className="artwork-picker-results">
          {single ? (
            <div className="artwork-suggestion">
              <ul className="artwork-candidates">
                {candidateCard(candidates[0], candidates[0].external_id || "candidate-0")}
              </ul>
              <div>
                <p>
                  {confident
                    ? "One confident match. Use it only if it is right."
                    : "One possible match. Use it only if it is right."}
                </p>
                <div className="quick-add-actions">
                  <Button variant="ghost" onClick={() => setShowList(true)}>
                    Choose another
                  </Button>
                  <Button variant="ghost" disabled={saving} onClick={onClose}>
                    Cancel
                  </Button>
                </div>
              </div>
            </div>
          ) : (
            <>
              <p className="artwork-notice">
                {candidates.length} {candidates.length === 1 ? "candidate" : "candidates"}. Pick one or
                keep the record without a cover.
              </p>
              <ul className="artwork-candidates">
                {candidates.map((candidate, index) =>
                  candidateCard(candidate, `${candidate.provider}/${candidate.external_id}/${index}`),
                )}
              </ul>
            </>
          )}
        </div>
      )}
    </Dialog>
  );
}
