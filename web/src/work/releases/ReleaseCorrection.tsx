import { useEffect, useRef, useState } from "react";
import { ApiError } from "../../api/client";
import { getReleaseBinding, rebindRelease, revokeRelease } from "../../api/releases";
import { identityLabel } from "./ReleasePage";
import { Button, Dialog } from "../../ui";

export const projectionChanged = "media-core:release-binding-changed";

export interface Correction {
  namespace: string;
  publicationId: string;
  edition: string;
  action: "rebind" | "revoke";
}

async function activeId({ namespace, publicationId, edition }: Correction) {
  const { active } = await getReleaseBinding(namespace, publicationId);
  if (active?.state === "active" && active.namespace === namespace &&
      active.publication_id === publicationId && active.edition_id === edition && active.id) {
    return active.id;
  }
}

const stale = "The binding changed. Refresh releases and review the current edition.";

// Open one explicit publication-level correction. A second GET catches a
// change while the dialog was open. The v1 mutation has no atomic CAS.
export function ReleaseCorrection({ offer, close }: { offer: Correction; close: () => void }) {
  const { namespace, publicationId, edition, action } = offer;
  const move = action === "rebind";
  const [target, setTarget] = useState("");
  const [binding, setBinding] = useState<string>();
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);
  const writing = useRef(false);
  const mounted = useRef(false);

  useEffect(() => {
    mounted.current = true;
    let current = true;
    activeId(offer).then(id => {
      if (!current) return;
      if (id) setBinding(id);
      else setError(stale);
    }).catch(() => {
      if (current) setError("Binding unavailable. Refresh releases before retrying.");
    });
    return () => { current = false; mounted.current = false; };
  }, [offer]);

  const destination = target.trim();
  const valid = !move || (destination !== "" && destination !== edition);
  async function confirm() {
    if (writing.current || !binding || !valid) return;
    writing.current = true;
    setSaving(true);
    setError("");
    try {
      const current = await activeId(offer);
      if (!mounted.current) return;
      if (current !== binding) {
        setBinding(undefined);
        setError(stale);
        return;
      }
      if (move) await rebindRelease({ namespace, publicationId, editionId: destination });
      else await revokeRelease({ namespace, publicationId });
      // A work can display both affected editions at once.
      window.dispatchEvent(new CustomEvent(projectionChanged, {
        detail: { from: edition, to: move ? destination : undefined },
      }));
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Change unconfirmed. Refresh releases to check the binding.");
    } finally {
      writing.current = false;
      setSaving(false);
    }
  }

  function dismiss() {
    if (!writing.current) close();
  }

  return <Dialog open title={move ? "Rebind publication" : "Revoke binding"} onClose={dismiss}
    footer={<>
      <Button onClick={dismiss} disabled={saving}>Cancel</Button>
      <Button variant={move ? "primary" : "danger"} onClick={() => void confirm()}
        disabled={saving || !binding || !valid}>{saving ? "Saving…" : "Confirm " + action}</Button>
    </>}>
    <div style={{ overflowWrap: "anywhere" }}>
      <p>Producer · <bdi>{identityLabel(namespace)}</bdi></p>
      <p>Publication · <bdi>{identityLabel(publicationId)}</bdi></p>
      <p>Current edition · {edition}</p>
      <p>{move ? "Move all releases for this publication to the specified edition." :
        "Return all releases for this publication to pending imports."} Reading progress and stored chapters stay in place.
        Automatic downloads linked to this binding may stop.</p>
      {move && <label className="library-field">New edition id
        <input value={target} disabled={saving} onChange={e => setTarget(e.target.value)} />
      </label>}
      {move && destination && <p>Destination · <bdi>{destination}</bdi></p>}
      {move && destination === edition && <p role="status">Choose a different edition.</p>}
      {!binding && !error && <p role="status">Checking the active binding…</p>}
      {error && <p role="alert">{error}</p>}
    </div>
  </Dialog>;
}
