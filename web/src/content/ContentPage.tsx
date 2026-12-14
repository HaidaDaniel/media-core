// Content library screen. It never invents content: when no library root is
// configured the screen shows a clear unavailable state. All mutations are
// explicit user actions behind the existing session/CSRF/Origin boundary.
import { useEffect, useState } from "react";
import type { FormEvent, JSX } from "react";
import { ApiError } from "../api/client";
import { Button, Card, EmptyState, Input, Skeleton } from "../ui";
import {
  bindLibrarySource,
  createDownloadJob,
  createTranslation,
  importExternalTranslation,
  importInbox,
  librarySource,
  libraryStatus,
  previewInboxImport,
  setPolicy,
  type DownloadJobWire,
  type ImportResultWire,
  type InboxPreviewWire,
  type LibraryStatusWire,
  type SourceViewWire,
} from "./contentApi";

function errorMessage(err: unknown): string {
  return err instanceof ApiError ? err.message : "request failed; try again";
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
  const [editionID, setEditionID] = useState("");

  useEffect(() => {
    let active = true;
    libraryStatus()
      .then((value) => { if (active) setStatus(value); })
      .catch((err: unknown) => { if (active) setLoadError(errorMessage(err)); });
    return () => { active = false; };
  }, []);

  async function lookup(event: FormEvent): Promise<void> {
    event.preventDefault();
    setViewError(null);
    setActionError(null);
    if (sourceID.trim() === "") return;
    try {
      setView(await librarySource(provider.trim(), sourceID.trim()));
    } catch (err) {
      setViewError(errorMessage(err));
    }
  }

  async function run(action: () => Promise<unknown>, success: string): Promise<void> {
    setActionError(null);
    setNotice(null);
    try {
      await action();
      setNotice(success);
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
          <p>{view.source.provider}/{view.source.external_id} · {view.source.language}</p>
          <p>Revision: {view.source.current_revision ?? "none"} · {view.revisions.length} historical revisions</p>
          <ul>
            {view.current_inventory?.chapters.map((chapter) => (
              <li key={chapter.number}>{chapter.number} — {chapter.filename}</li>
            ))}
          </ul>
          <form onSubmit={(event) => {
            event.preventDefault();
            void run(() => setPolicy({ provider: view.source.provider, source_id: view.source.external_id, mode: "automatic", enabled: true }), "Automatic download policy enabled");
          }} className="content-form">
            <Button size="sm" type="submit">Enable automatic downloads</Button>
          </form>
          <form onSubmit={(event) => {
            event.preventDefault();
            void run(() => createDownloadJob({
              provider: view.source.provider, source_id: view.source.external_id,
              missing_chapters: [], refresh_chapters: [], remove_chapters: [],
              trigger: "manual", max_attempts: 3,
            }) as Promise<DownloadJobWire>, "Download requested");
          }} className="content-form">
            <Button size="sm" type="submit">Request download update</Button>
          </form>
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
            <form onSubmit={(event) => {
              event.preventDefault();
              if (importName.trim() === "" || provider.trim() === "" || sourceID.trim() === "") return;
              void run(async () => {
                const result: ImportResultWire = await importInbox({
                  name: importName.trim(), provider: provider.trim(),
                  source_id: sourceID.trim(), language: "ja",
                  title: preview.title ?? importName.trim(), dry_run: false,
                  override_duplicates: overrideDuplicates,
                });
                setPreview(null);
                setNotice(result.revision_id !== null ? `Imported revision ${result.revision_id}` : `Import ${result.status}`);
              }, "Import requested");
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
        <form onSubmit={(event) => {
          event.preventDefault();
          if (editionID.trim() === "" || view === null) return;
          void run(() => createTranslation({
            edition_id: editionID.trim(), language: "en",
            source_id: view.source.external_id,
            source_revision: view.source.current_revision ?? "",
            translator_run_id: `web-${Date.now()}`,
          }), "Translation draft created");
        }} className="content-form">
          <Input aria-label="Edition id" placeholder="Edition id" value={editionID} onChange={(event) => setEditionID(event.target.value)} />
          <Button size="sm" type="submit">Create translation draft</Button>
        </form>
        <p className="content-hint">Imported external translations bind to a confirmed existing revision; they are recorded with origin "imported", never as a machine run.</p>
        {view !== null && (
          <form onSubmit={(event) => {
            event.preventDefault();
            if (editionID.trim() === "" || view === null || view.source.current_revision === null) return;
            void run(() => importExternalTranslation({
              edition_id: editionID.trim(),
              provider: view.source.provider, source_id: view.source.external_id,
              source_revision: view.source.current_revision ?? "",
              language: translationLanguage,
              chapters: translationText.trim() === "" ? [] : [{ number: 1, text: translationText }],
            }), "External translation imported");
          }} className="content-form">
            <Input aria-label="Translation language" placeholder="Translation language" value={translationLanguage} onChange={(event) => setTranslationLanguage(event.target.value)} />
            <textarea aria-label="Translated text" value={translationText} onChange={(event) => setTranslationText(event.target.value)} />
            <Button size="sm" type="submit">Import external translation</Button>
          </form>
        )}
      </Card>

      <Card>
        <h2>Bind a source</h2>
        <p className="content-hint">Binding requires an existing edition. No identity is inferred from a title.</p>
        <form onSubmit={(event) => {
          event.preventDefault();
          if (editionID.trim() === "" || sourceID.trim() === "") return;
          void run(() => bindLibrarySource({
            provider: provider.trim(), source_id: sourceID.trim(),
            edition_id: editionID.trim(), language: "ja", title: sourceID.trim(),
          }), "Source bound");
        }} className="content-form">
          <Button size="sm" type="submit">Bind source to edition</Button>
        </form>
      </Card>
    </section>
  );
}
