import { useEffect, useRef, useState } from "react";
import { ApiError } from "../api/client";
import { Button, Card, Input } from "../ui";
import { importInbox, previewInboxImport, type ImportInput, type ImportResultWire,
  type InboxPreviewWire, type SourceWire } from "./contentApi";

type Target = InboxPreviewWire & Omit<ImportInput, "override_duplicates" | "dry_run">;

function bound(preview: InboxPreviewWire): preview is Target {
  return !!preview.provider && !!preview.source_id && !!preview.edition_id && !!preview.language &&
    !!preview.title && typeof preview.base_revision === "string" &&
    (preview.base_revision === "" || /^[a-f0-9]{64}$/.test(preview.base_revision)) &&
    !!preview.preview_id && /^[a-f0-9]{64}$/.test(preview.preview_id);
}

// The parent keys this form by the target including any looked-up
// revision. Changing that context discards both approval and pending reads.
export function ContentInbox({ provider, source, current, name, setName, importing, setImporting, onImported }: {
  provider: string;
  source: string;
  current?: SourceWire;
  name: string;
  setName: (name: string) => void;
  importing: boolean;
  setImporting: (busy: boolean) => void;
  onImported: (target: Target, result: ImportResultWire) => void;
}) {
  const [preview, setPreview] = useState<InboxPreviewWire>();
  const [override, setOverride] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const generation = useRef(0);
  const writing = useRef(false);
  useEffect(() => () => { generation.current++; }, []);

  function reset() {
    generation.current++;
    setError("");
    setOverride(false);
    setPreview(undefined);
    setLoading(false);
  }

  async function inspect() {
    if (writing.current || importing || !name.trim()) return;
    reset();
    setLoading(true);
    const read = generation.current;
    const target = provider && source ? { provider, source_id: source } : undefined;
    try {
      const next = await previewInboxImport(name, target);
      if (read !== generation.current) return;
      if (next.name !== name || (target ? !bound(next) || next.provider !== provider || next.source_id !== source ||
        (current && (current.edition_id !== next.edition_id || (current.current_revision ?? "") !== next.base_revision))
        : !!next.preview_id)) {
        setError("The preview does not match the current target. Refresh the source and preview again.");
        return;
      }
      setPreview(next);
    } catch (err) {
      if (read === generation.current) setError(err instanceof ApiError ? err.message : "Could not preview this entry.");
    } finally {
      if (read === generation.current) setLoading(false);
    }
  }

  const duplicates = !!preview?.duplicates?.length;
  async function confirm() {
    if (!preview || !bound(preview) || preview.name !== name || preview.provider !== provider ||
        preview.source_id !== source || duplicates !== override || writing.current || importing) return;
    writing.current = true;
    setImporting(true);
    const read = generation.current;
    try {
      const result = await importInbox({
        name: preview.name, provider: preview.provider, source_id: preview.source_id,
        preview_id: preview.preview_id, edition_id: preview.edition_id, base_revision: preview.base_revision,
        title: preview.title, language: preview.language, dry_run: false, override_duplicates: override,
      });
      if (read !== generation.current) return;
      if (result.name !== name || !result.revision_id) throw new Error();
      reset();
      onImported(preview, result);
    } catch (err) {
      if (read !== generation.current) return;
      reset();
      setError((err instanceof ApiError ? err.message : "Import outcome unknown.") +
        " Check the source and preview again before confirming.");
    } finally {
      writing.current = false;
      setImporting(false);
    }
  }

  return <Card style={{ overflowWrap: "anywhere" }}>
    <h2>Manual import</h2>
    <p className="content-hint">Inspect a staged TXT, EPUB, PDF or chapter directory. Select a bound provider and source above to publish.</p>
    <form className="content-form" onSubmit={e => { e.preventDefault(); void inspect(); }}>
      <Input aria-label="Inbox entry name" placeholder="Inbox entry name" value={name} disabled={importing}
        onChange={event => { reset(); setName(event.target.value); }} />
      <Button size="sm" type="submit" disabled={importing || loading || !name.trim()}>Preview entry</Button>
    </form>
    {loading && <p role="status">Inspecting inbox entry…</p>}
    {error && <p className="form-error" role="alert">{error}</p>}
    {preview && <div>
      <p><bdi style={{ whiteSpace: "break-spaces" }}>{preview.name}</bdi> · {preview.format} · {preview.chapters} chapter(s)
        {preview.title && " · " + preview.title}{preview.creator && " · " + preview.creator}
        {preview.language && " · " + preview.language}</p>
      {duplicates && <>
        <p className="content-hint">Duplicate title candidates:</p>
        <ul>{preview.duplicates?.map((d, i) =>
          <li key={i}>{d.title} ({d.where}{d.work_id && ", work " + d.work_id}{d.name && ", entry " + d.name})</li>)}</ul>
      </>}
      {preview.warnings?.map((warning, i) => <p key={i}>{warning}</p>)}
      {bound(preview) ? <>
        <p>Target · {preview.provider} / {preview.source_id} · <a href={"/editions/" + encodeURIComponent(preview.edition_id)}>
          Edition {preview.edition_id}</a></p>
        {preview.base_revision && <p>This replaces the current revision {preview.base_revision}. Earlier versions are retained.</p>}
        <form className="content-form" onSubmit={e => { e.preventDefault(); void confirm(); }}>
          {duplicates && <label className="content-hint"><input type="checkbox" checked={override} disabled={importing}
            onChange={event => setOverride(event.target.checked)} /> Override duplicate detection</label>}
          <Button size="sm" type="submit" disabled={importing || (duplicates && !override)}>
            {importing ? "Importing…" : "Confirm import"}</Button>
        </form>
      </> : <p role="status">Inspection only. Select a source and preview again to import.</p>}
    </div>}
  </Card>;
}
