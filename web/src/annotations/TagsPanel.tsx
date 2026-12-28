// The compact tag panel: the work or edition's active tags with explicit detach
// actions and a plain attach input. Tag names are normalized and bounded by
// the server (1-64 characters); attach and detach are idempotent, audited
// and never alter consumption, so a translation-candidate tag is searchable
// without any workflow engine. A failed action keeps the typed tag beside a
// distinguishable error and the prior tags intact.
import { useState } from "react";
import type { JSX } from "react";
import { ApiError } from "../api/client";
import { attachTag, detachTag, type AnnotatedEditionView } from "./annotationsApi";
import type { WorkViewWire } from "../work/workApi";

type TagsPanelProps =
  | { edition: AnnotatedEditionView; onUpdated: (view: AnnotatedEditionView) => void }
  | { work: WorkViewWire; onUpdated: (view: WorkViewWire) => void };

function errorMessage(e: unknown): string {
  if (e instanceof ApiError) return e.message;
  if (e instanceof Error) return e.message;
  return "Something went wrong";
}

export function TagsPanel(props: TagsPanelProps): JSX.Element {
  const target = "work" in props ? props.work : props.edition;
  const tags = target.tags ?? [];
  const [tag, setTag] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function change(name: string, detach: boolean): Promise<void> {
    if (busy) return;
    if (!name) {
      setError("Enter a tag name.");
      return;
    }
    setBusy(true);
    setError(null);
    const mutate = detach ? detachTag : attachTag;
    const input = { targetId: target.id, tag: name, expectedRevision: target.revision };
    try {
      if ("work" in props) {
        props.onUpdated(await mutate({ ...input, target: "work" }));
      } else {
        props.onUpdated(await mutate({ ...input, target: "edition" }));
      }
      if (!detach) setTag("");
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div>
      {tags.length > 0 ? (
        <ul className="work-tag-list">
          {tags.map((t) => (
            <li key={t}>
              <span>{t}</span>
              <button
                type="button"
                aria-label={`Detach ${t}`}
                disabled={busy}
                onClick={() => void change(t, true)}
              >
                ×
              </button>
            </li>
          ))}
        </ul>
      ) : (
        <p className="login-hint">No tags.</p>
      )}
      {error !== null && (
        <div className="library-error">
          <p role="alert">{error}</p>
        </div>
      )}
      <form
        className="library-toolbar"
        onSubmit={(e) => {
          e.preventDefault();
          void change(tag.trim(), false);
        }}
      >
        <label className="library-field">
          <span>Tag</span>
          <input
            type="text"
            value={tag}
            placeholder="Add a tag"
            onChange={(e) => setTag(e.target.value)}
            disabled={busy}
          />
        </label>
        <button type="submit" disabled={busy}>
          Attach tag
        </button>
      </form>
    </div>
  );
}
