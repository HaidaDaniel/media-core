// Content library screen. It never invents content: when no library root is
// configured the screen shows a clear unavailable state. All mutations are
// explicit user actions behind the existing session/CSRF/Origin boundary.
//
// Task 0100 audit fixes: the wire shapes match the Go serialization one for
// one (SourceWire.source is the external identity, SourceWire.source_id the
// internal row id); translation forms act on the looked-up source; import
// results surface the real revision or quarantine reason; and the published,
// downloaded, translated and read chapter counts are rendered from four
// distinct fields, never from one shared counter.
import { useEffect, useRef, useState } from "react";
import type { FormEvent, JSX } from "react";
import { isBook, ReadOriginal } from "../reader/OriginalLinks";
import { Downloads, LocalRefresh } from "./Downloads";
import { ApiError } from "../api/client";
import { Button, Card, EmptyState, Input, Skeleton } from "../ui";
import {
  bindLibrarySource,
  createTranslation,
  importExternalTranslation,
  importInbox,
  libraryEdition,
  librarySource,
  libraryStatus,
  previewInboxImport,
  setPolicy,
  type EditionContentWire,
  type ImportResultWire,
  type InboxPreviewWire,
  type LibraryStatusWire,
  type RevisionWire,
  type SourceViewWire,
} from "./contentApi";

function errorMessage(err: unknown): string {
  return err instanceof ApiError ? err.message : "request failed; try again";
}

// publishedChapters reads the chapter count of the source's current
// published revision. It is distinct from the downloaded inventory count.
function publishedChapters(view: SourceViewWire): RevisionWire | undefined {
  const current = view.source.current_revision;
  if (current === undefined || current === "") return undefined;
  return view.revisions.find((revision) => revision.revision_id === current);
}

export function ContentPage(): JSX.Element {
  const [status, setStatus] = useState<LibraryStatusWire | null>(null);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [provider, setProvider] = useState("narou");
  const [sourceID, setSourceID] = useState("");
  const [view, setView] = useState<SourceViewWire | null>(null);
  const [viewError, setViewError] = useState<string | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [importName, setImportName] = useState("");
  const [preview, setPreview] = useState<InboxPreviewWire | null>(null);
  const [overrideDuplicates, setOverrideDuplicates] = useState(false);
  const [translationLanguage, setTranslationLanguage] = useState("ru");
  const [translationText, setTranslationText] = useState("");
  const [textTarget, setTextTarget] = useState("");
  const [bindEditionID, setBindEditionID] = useState("");
  const [editionLookup, setEditionLookup] = useState("");
  const [editionContent, setEditionContent] = useState<EditionContentWire | null>(null);
  const sourceRead = useRef(0);
  const editionRead = useRef(0);
  const displayedEdition = useRef("");
  const [revisionPending, setRevisionPending] = useState(false);
  const [editionError, setEditionError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    libraryStatus()
      .then((value) => { if (active) setStatus(value); })
      .catch((err: unknown) => { if (active) setLoadError(errorMessage(err)); });
    return () => { active = false; };
  }, []);

  async function loadEdition(editionID: string): Promise<void> {
    const read = ++editionRead.current;
    displayedEdition.current = editionID.trim();
    setEditionError(null);
    if (editionID.trim() === "") {
      setEditionContent(null);
      return;
    }
    try {
      const next = await libraryEdition(editionID.trim());
      if (next.edition.id !== editionID.trim()) throw new Error();
      if (editionRead.current === read) setEditionContent(next);
    } catch (err) {
      if (editionRead.current !== read) return;
      setEditionContent(null);
      setEditionError(errorMessage(err));
    }
  }

  async function lookup(event: FormEvent): Promise<void> {
    event.preventDefault();
    setViewError(null);
    setActionError(null);
    if (sourceID.trim() === "") return;
    const read = ++sourceRead.current;
    setNotice(null);
    setRevisionPending(false);
    setView(null);
    void loadEdition("");
    try {
      const next = await librarySource(provider.trim(), sourceID.trim());
      if (sourceRead.current !== read) return;
      if (next.source.source.provider !== provider.trim() || next.source.source.id !== sourceID.trim()) throw new Error();
      setView(next);
      setEditionLookup(next.source.edition_id);
      void loadEdition(next.source.edition_id);
    } catch (err) {
      if (sourceRead.current !== read) return;
      // A failed lookup clears the previous source: the screen only ever
      // shows actions bound to the last successful lookup.
      setView(null);
      setViewError(errorMessage(err));
    }
  }

  // Download status can advance without another source lookup. Refresh
  // the actual publication before allowing reads or new translation drafts.
  async function refreshPublication(revision?: string) {
    if (!view || (view.source.current_revision === revision && !revisionPending)) return;
    const read = ++sourceRead.current;
    setRevisionPending(true);
    const { source, edition_id: edition, source_id: row } = view.source;
    try {
      const next = await librarySource(source.provider, source.id);
      if (read !== sourceRead.current) return;
      if (next.source.source_id !== row || next.source.edition_id !== edition ||
        next.source.current_revision !== revision) throw new Error();
      setViewError(null);
      setView(next);
      setRevisionPending(false);
      if (displayedEdition.current === edition) void loadEdition(edition);
    } catch {
      if (read === sourceRead.current) setViewError("The local revision changed. Refresh status to reload the current copy.");
    }
  }

  async function run<T>(action: () => Promise<T>, success: string | ((value: T) => string)): Promise<void> {
    setActionError(null);
    setNotice(null);
    try {
      const value = await action();
      setNotice(typeof success === "function" ? success(value) : success);
    } catch (err) {
      setActionError(errorMessage(err));
    }
  }

  if (loadError !== null) {
    return <section className="content-page"><p className="form-error" role="alert">{loadError}</p></section>;
  }
  if (status === null) {
    return <section className="content-page"><Skeleton /></section>;
  }
  if (!status.configured || !status.library_root_configured) {
    return (
      <section className="content-page">
        <h1>Content library</h1>
        <EmptyState title="Content library not configured">Set MEDIA_CORE_LIBRARY_ROOT to enable source revisions, translations and acquisition jobs.</EmptyState>
      </section>
    );
  }

  const imported = view !== null;
  const currentRevision = imported ? publishedChapters(view) : undefined;
  const currentTarget = imported ? view.source.source_id + "/" + view.source.current_revision : "";
  const targetChanged = translationText.trim() !== "" && currentTarget !== textTarget;
  const hasRevision = imported && !revisionPending && view.source.current_revision !== undefined && view.source.current_revision !== "";

  return (
    <section className="content-page">
      <h1>Content library</h1>
      <p className="content-hint">Sources, immutable revisions and translation progress from the local library root.</p>

      <Card>
        <form onSubmit={(event) => void lookup(event)} className="content-form">
          <Input aria-label="Provider" placeholder="Provider" value={provider} onChange={(event) => setProvider(event.target.value)} />
          <Input aria-label="Source id" placeholder="Source id" value={sourceID} onChange={(event) => setSourceID(event.target.value)} />
          <Button size="sm" type="submit">Find source</Button>
        </form>
      </Card>

      {viewError !== null && <p className="form-error" role="alert">{viewError}</p>}
      {actionError !== null && <p className="form-error" role="alert">{actionError}</p>}
      {notice !== null && <p className="content-notice" role="status">{notice}</p>}

      {view !== null && (
        <Card>
          <h2>{view.source.title}</h2>
          {!revisionPending && editionContent?.edition.id === view.source.edition_id && isBook(editionContent.edition.kind) && (
            <ReadOriginal view={view} />
          )}
          <p>{view.source.source.provider}/{view.source.source.id} · {view.source.language}</p>
          <p className="content-hint">
            Local library · Published: {currentRevision !== undefined ? `${currentRevision.chapter_count} chapter(s) (current revision)` : "unknown"} ·{" "}
            Downloaded: {view.current_inventory != null ? `${view.current_inventory.chapters.length} chapter(s) (current inventory)` : "unavailable"}
          </p>
          <p>Revision: {view.source.current_revision ?? "none"} · {view.revisions.length} historical revisions</p>
          {revisionPending && <p role="status">Waiting for a current local copy…</p>}
          {view.current_inventory && <LocalChapters key={view.source.source_id + "/" + view.source.current_revision}
            inventory={view.current_inventory} />}
          {view.source.source.provider === "narou" ?
            <Downloads key={view.source.source_id} view={view} onRevision={revision => void refreshPublication(revision)} /> :
            <>
              <Button size="sm" onClick={() => void run(() => setPolicy({
                provider: view.source.source.provider, source_id: view.source.source.id, mode: "automatic", enabled: true,
              }), "Automatic download policy enabled")}>Enable automatic downloads</Button>
              <LocalRefresh key={view.source.source_id} view={view} disabled={false} />
            </>}
        </Card>
      )}

      <Card>
        <h2>Manual import</h2>
        <p className="content-hint">Preview one staged inbox entry (single .txt, .epub, .pdf or a canonical chapter directory) before confirming. Duplicates are detected, not silently merged.</p>
        <form onSubmit={(event) => {
          event.preventDefault();
          if (importName.trim() === "") return;
          void run(async () => {
            setPreview(await previewInboxImport(importName.trim()));
          }, "Preview ready");
        }} className="content-form">
          <Input aria-label="Inbox entry name" placeholder="Inbox entry name" value={importName} onChange={(event) => setImportName(event.target.value)} />
          <Button size="sm" type="submit">Preview entry</Button>
        </form>
        {preview !== null && (
          <div>
            <p>{preview.format} · {preview.chapters} chapter(s){preview.title !== undefined && preview.title !== "" ? ` · "${preview.title}"` : ""}{preview.creator !== undefined && preview.creator !== "" ? ` · ${preview.creator}` : ""}{preview.language !== undefined && preview.language !== "" ? ` · ${preview.language}` : ""}</p>
            {preview.duplicates !== undefined && preview.duplicates.length > 0 && (
              <div>
                <p className="content-hint">Duplicate title candidates:</p>
                <ul>
                  {preview.duplicates.map((d, i) => (
                    <li key={i}>{d.title} ({d.where}{d.work_id !== undefined && d.work_id !== "" ? `, work ${d.work_id}` : ""}{d.name !== undefined && d.name !== "" ? `, entry ${d.name}` : ""})</li>
                  ))}
                </ul>
              </div>
            )}
            {preview.warnings !== undefined && preview.warnings.length > 0 && (
              <ul>{preview.warnings.map((warning, i) => <li key={i}>{warning}</li>)}</ul>
            )}
            {(provider.trim() === "" || sourceID.trim() === "") && (
              <p className="content-hint">A provider and source id (top form) are required to confirm; the source must already be bound to an edition.</p>
            )}
            <form onSubmit={(event) => {
              event.preventDefault();
              if (importName.trim() === "" || provider.trim() === "" || sourceID.trim() === "") return;
              void run(async (): Promise<ImportResultWire> => {
                const result = await importInbox({
                  name: importName.trim(), provider: provider.trim(),
                  source_id: sourceID.trim(),
                  language: preview.language !== undefined && preview.language !== "" ? preview.language : "ja",
                  title: preview.title ?? importName.trim(), dry_run: false,
                  override_duplicates: overrideDuplicates,
                });
                setPreview(null);
                return result;
              }, (result: ImportResultWire) => {
                // The real server signals quarantine through the error path:
                // importInbox rejects with the quarantine reason, which
                // run() surfaces in the alert. A successful result is either
                // a published revision or a dry-run validation.
                if (result.revision_id !== undefined && result.revision_id !== "") {
                  return `Imported revision ${result.revision_id} (${result.chapters} chapter(s))`;
                }
                if (result.quarantine !== undefined && result.quarantine !== "") {
                  return `Import quarantined: ${result.reason ?? "see the quarantine reason file"}`;
                }
                return `Import ${result.status}`;
              });
            }} className="content-form">
              <label className="content-hint">
                <input type="checkbox" checked={overrideDuplicates} onChange={(event) => setOverrideDuplicates(event.target.checked)} />
                Override duplicate detection
              </label>
              <Button size="sm" type="submit">Confirm import</Button>
            </form>
          </div>
        )}
      </Card>

      <Card>
        <h2>Translation version</h2>
        <p className="content-hint">
          Both forms act on the source loaded above. Machine drafts are recorded with origin "machine"; imported
          external translations bind to the confirmed existing revision and are recorded with origin "imported",
          never as a machine run.
        </p>
        <div className="content-form">
          <Input aria-label="Translation language" placeholder="Translation language" value={translationLanguage} onChange={(event) => setTranslationLanguage(event.target.value)} />
        </div>
        {!imported && <p className="content-hint">Look up a source first: drafts and imports bind to its confirmed revision.</p>}
        {imported && (
          <form onSubmit={(event) => {
            event.preventDefault();
            if (!hasRevision) return;
            void run(() => createTranslation({
              edition_id: view.source.edition_id, language: translationLanguage,
              source_id: view.source.source_id,
              source_revision: view.source.current_revision ?? "",
              translator_run_id: `web-${Date.now()}`,
            }), "Translation draft created");
          }} className="content-form">
            <Button size="sm" type="submit">Create translation draft</Button>
          </form>
        )}
        {imported && !hasRevision && (
          <p className="content-hint">A published source revision is required before a draft or an external translation can bind.</p>
        )}
        {imported && (
          <form onSubmit={(event) => {
            event.preventDefault();
            if (!hasRevision || targetChanged) return;
            void run(() => importExternalTranslation({
              edition_id: view.source.edition_id,
              provider: view.source.source.provider, source_id: view.source.source.id,
              source_revision: view.source.current_revision ?? "",
              language: translationLanguage,
              chapters: translationText.trim() === "" ? [] : [{ number: 1, text: translationText }],
            }), "External translation imported");
          }} className="content-form">
            <textarea aria-label="Translated text" value={translationText} onChange={event => {
              if (!translationText.trim()) setTextTarget(currentTarget);
              setTranslationText(event.target.value);
            }} />
            {targetChanged && <>
              <p role="alert">The original changed. Review the text before attaching it to this revision.</p>
              <Button size="sm" onClick={() => setTextTarget(currentTarget)}>Use text for this revision</Button>
            </>}
            <Button size="sm" type="submit" disabled={targetChanged}>Import external translation</Button>
          </form>
        )}
      </Card>

      <Card>
        <h2>Edition content &amp; translations</h2>
        <p className="content-hint">
          Chapter counts stay distinct: published comes from the current revision manifest, downloaded from the
          current inventory, translated from translation progress and read from personal reading progress. Only
          real translation_versions rows are listed.
        </p>
        <form onSubmit={(event) => {
          event.preventDefault();
          void loadEdition(editionLookup);
        }} className="content-form">
          <Input aria-label="Edition id" placeholder="Edition id" value={editionLookup} onChange={(event) => setEditionLookup(event.target.value)} />
          <Button size="sm" type="submit">Load edition</Button>
        </form>
        {editionError !== null && <p className="form-error" role="alert">{editionError}</p>}
        {editionContent !== null && (
          <div>
            <p>
              Translated: {editionContent.translation_progress.translated} of {editionContent.translation_progress.total} chapter(s)
              {" · stale "}{editionContent.translation_progress.stale}
              {" · approved "}{editionContent.translation_progress.approved}
            </p>
            <p>
              Read (chapter unit): {editionContent.edition.progress.chapter != null
                ? `${editionContent.edition.progress.chapter.position}${editionContent.edition.progress.chapter.total != null ? ` of ${editionContent.edition.progress.chapter.total}` : ""}`
                : "no reading progress recorded"}
            </p>
            <ul>
              {editionContent.sources.map((src) => {
                const revision = publishedChapters(src);
                return (
                  <li key={src.source.source_id}>
                    {src.source.source.provider}/{src.source.source.id}: published {revision !== undefined ? revision.chapter_count : "—"} ·{" "}
                    downloaded {src.current_inventory != null ? src.current_inventory.chapters.length : "—"} · {src.revisions.length} revision(s)
                  </li>
                );
              })}
            </ul>
            {editionContent.translations.length === 0 ? (
              <p className="content-hint">No translation versions recorded for this edition.</p>
            ) : (
              <ul>
                {editionContent.translations.map((translation) => (
                  <li key={translation.id}>
                    {translation.language} · origin {translation.origin} · {translation.status} · revision {translation.source_revision.slice(0, 8)} · created {translation.created_at}
                  </li>
                ))}
              </ul>
            )}
          </div>
        )}
      </Card>

      <Card>
        <h2>Bind a source</h2>
        <p className="content-hint">Binding requires an existing edition and uses the provider and source id from the top form. No identity is inferred from a title.</p>
        <form onSubmit={(event) => {
          event.preventDefault();
          if (bindEditionID.trim() === "" || sourceID.trim() === "") return;
          void run(() => bindLibrarySource({
            provider: provider.trim(), source_id: sourceID.trim(),
            edition_id: bindEditionID.trim(), language: "ja", title: sourceID.trim(),
          }), "Source bound");
        }} className="content-form">
          <Input aria-label="Edition id to bind" placeholder="Edition id" value={bindEditionID} onChange={(event) => setBindEditionID(event.target.value)} />
          <Button size="sm" type="submit">Bind source to edition</Button>
        </form>
      </Card>
    </section>
  );
}

function LocalChapters({ inventory }: { inventory: NonNullable<SourceViewWire["current_inventory"]> }) {
  const [offset, setOffset] = useState(0);
  return <details className="local-inventory">
    <summary>Downloaded chapters (current inventory)</summary>
    <ul>
      {inventory.chapters.slice(offset, offset + 50).map(c => <li key={c.number}>{c.number} — {c.filename}</li>)}
    </ul>
    {offset > 0 && <Button size="sm" onClick={() => setOffset(offset - 50)}>Previous local chapters</Button>}
    {offset + 50 < inventory.chapters.length && <Button size="sm" onClick={() => setOffset(offset + 50)}>Next local chapters</Button>}
  </details>;
}
