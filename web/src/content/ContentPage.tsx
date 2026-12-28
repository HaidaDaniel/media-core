// Content library screen. It never invents content: when no library root is
// configured the screen shows a clear unavailable state. All mutations are
// explicit user actions behind the existing session/CSRF/Origin boundary.
//
// Task 0100 audit fixes: the wire shapes match the Go serialization one for
// one (SourceWire.source is the external identity, SourceWire.source_id the
// internal row id); translation forms act on the looked-up source; import
// results surface the real revision or validation error. The published,
// downloaded, translated and read chapter counts are rendered from four
// distinct fields, never from one shared counter.
import { useEffect, useMemo, useRef, useState } from "react";
import type { FormEvent, JSX } from "react";
import { isBook, ReadOriginal } from "../reader/OriginalLinks";
import { Downloads, LocalRefresh } from "./Downloads";
import { useInRouterContext, useLocation } from "react-router-dom";
import { EditionSearch } from "./InboxDestination";
import { InboxPicker } from "./InboxPicker";
import { contentRoute, inboxLink, matchesEdition, matchesSource, ReturnLinks, type BookTarget, type ContentRoute } from "./contentLinks";
import { ContentInbox } from "./contentInbox";
import { ApiError } from "../api/client";
import { Badge, Button, Card, EmptyState, Input, Skeleton } from "../ui";
import {
  bindLibrarySource,
  createTranslation,
  importExternalTranslation,
  libraryEdition,
  librarySource,
  libraryStatus,
  setPolicy,
  type EditionContentWire,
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
  return useInRouterContext() ? <ContentFromLink /> : <ContentView route={{ inbox: false }} />;
}

function ContentFromLink() {
  const { search } = useLocation();
  const route = useMemo(() => contentRoute(search), [search]);
  return route ? <ContentView key={search} route={route} /> :
    <p role="alert">Invalid content link. <a href="/content">Open Content</a></p>;
}

function ContentView({ route }: { route: ContentRoute }): JSX.Element {
  const linked = route.inbox ? undefined : route.target;
  const [status, setStatus] = useState<LibraryStatusWire | null>(null);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [provider, setProvider] = useState(linked ? "" : "narou");
  const [sourceID, setSourceID] = useState("");
  const [view, setView] = useState<SourceViewWire | null>(null);
  const [viewError, setViewError] = useState<string | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [importName, setImportName] = useState("");
  const [importing, setImporting] = useState(false);
  const [translationLanguage, setTranslationLanguage] = useState("ru");
  const [translationText, setTranslationText] = useState("");
  const [savingText, setSavingText] = useState(false);
  const [textResult, setTextResult] = useState<{ ok: boolean; message: string } | null>(null);
  const [textTarget, setTextTarget] = useState("");
  const [target, setTarget] = useState<BookTarget | undefined>(linked);
  const [bindLanguage, setBindLanguage] = useState("");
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

  useEffect(() => {
    if (!linked || !status?.library_root_configured || !status.configured) return;
    let active = true;
    const read = ++sourceRead.current;
    const edition = ++editionRead.current;
    libraryEdition(linked.edition).then(result => {
      if (!active || sourceRead.current !== read || editionRead.current !== edition) return;
      const match = result.sources.find(src => matchesSource(src, linked));
      if (!match || !matchesEdition(result, linked) || !isBook(result.edition.kind)) throw new Error();
      displayedEdition.current = linked.edition;
      setProvider(linked.provider);
      setSourceID(linked.source);
      setView(match);
      setEditionLookup(linked.edition);
      setEditionContent(result);
    }).catch(() => {
      if (active && sourceRead.current === read && editionRead.current === edition)
        setViewError("This source no longer matches the linked edition or is unavailable. Return to the work to choose again.");
    });
    return () => { active = false; };
  }, [linked, status]);

  async function loadEdition(editionID: string, expected?: BookTarget): Promise<void> {
    const read = ++editionRead.current;
    displayedEdition.current = editionID.trim();
    setEditionError(null);
    if (editionID.trim() === "") {
      setEditionContent(null);
      return;
    }
    try {
      const next = await libraryEdition(editionID.trim());
      if (next.edition.id !== editionID.trim() || (expected &&
          (!matchesEdition(next, expected) || !isBook(next.edition.kind)))) throw new Error();
      if (editionRead.current === read) setEditionContent(next);
    } catch (err) {
      if (editionRead.current !== read) return;
      setEditionContent(null);
      setEditionError(expected ? "This edition is no longer available. Choose another book or try again." : errorMessage(err));
    }
  }

  function selectSource(next: SourceViewWire | null) {
    ++sourceRead.current;
    ++editionRead.current;
    setView(next);
    setViewError(null);
    setActionError(null);
    setNotice(null);
    setTextResult(null);
    setRevisionPending(false);
    setProvider(next?.source.source.provider ?? "");
    setSourceID(next?.source.source.id ?? "");
    setBindLanguage("");
    setBindEditionID("");
    // Keep the user's text and original target. Switching sources requires
    // explicit reattachment before the text can be submitted.
  }

  async function openSource(book: BookTarget, selected: SourceViewWire) {
    if (importing || savingText) return;
    // An edition can change while the user is choosing a copy. Reconfirm
    // both the external identity and the binding before showing actions.
    selectSource(null);
    const read = sourceRead.current;
    const edition = editionRead.current;
    setRevisionPending(true);
    try {
      const fresh = await libraryEdition(book.edition);
      if (read !== sourceRead.current || edition !== editionRead.current) return;
      const original = selected.source;
      const matches = fresh.sources.filter(item => item.source.source_id === original.source_id &&
        matchesSource(item, { ...book, provider: original.source.provider, source: original.source.id }));
      if (!matchesEdition(fresh, book) || !isBook(fresh.edition.kind) || matches.length !== 1) throw new Error();
      setEditionContent(fresh);
      selectSource(matches[0]);
    } catch {
      if (read !== sourceRead.current || edition !== editionRead.current) return;
      setRevisionPending(false);
      setViewError("This source is unavailable or changed. Check the edition and try again.");
    }
  }

  function chooseBook(book?: BookTarget) {
    selectSource(null);
    setTarget(book);
    setEditionContent(null);
    setEditionLookup(book?.edition ?? "");
    void loadEdition(book?.edition ?? "", book);
  }

  function editIdentity(nextProvider: string, nextID: string) {
    // Editing a field is enough to supersede any in-flight request.
    // Preserve an entered inbox name so the user can preview it again.
    chooseBook();
    setProvider(nextProvider);
    setSourceID(nextID);
  }

  async function lookup(event: FormEvent): Promise<void> {
    event.preventDefault();
    setViewError(null);
    setActionError(null);
    if (importing || savingText || !sourceID.trim()) return;
    const read = ++sourceRead.current;
    setTarget(undefined);
    setTextResult(null);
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
    setTextResult(null);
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
    const read = sourceRead.current;
    try {
      const value = await action();
      if (sourceRead.current !== read) return;
      setNotice(typeof success === "function" ? success(value) : success);
    } catch (err) {
      if (sourceRead.current === read) setActionError(errorMessage(err));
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

  if (route.inbox) return <InboxPicker initial={route.target} />;

  const busy = importing || savingText;
  const chosen = target && editionContent && matchesEdition(editionContent, target) ? editionContent : null;
  const sources = chosen?.sources.filter(item => item.source.edition_id === target?.edition) ?? [];
  const imported = view !== null;
  const currentRevision = imported ? publishedChapters(view) : undefined;
  const currentTarget = imported ? view.source.source_id + "/" + view.source.current_revision : "";
  const targetChanged = translationText.trim() !== "" && currentTarget !== textTarget;
  const hasRevision = imported && !revisionPending && view.source.current_revision !== undefined && view.source.current_revision !== "";

  return (
    <section className="content-page">
      <h1>Content library</h1>
      <Card className="book-chooser">
        {!target ? <>
          <h2>Find a book</h2>
          <EditionSearch initial="" onChoose={chooseBook} disabled={busy} />
        </> : <>
          <div className="content-form">
            <h2>{chosen?.edition.titles.find(t => t.preferred)?.text || chosen?.edition.titles[0]?.text || "Book sources"}</h2>
            <Button disabled={busy} onClick={() => chooseBook()}>Change book</Button>
          </div>
          {chosen && <>
            <ReturnLinks target={target} />
            {sources.length === 0 && <p>No sources yet. Attach a staged book to this edition.</p>}
            <div className="source-options">{sources.map((item, index) => {
              const { source, current_inventory } = item;
              const sameName = sources.some(other => other !== item && other.source.title === source.title &&
                other.source.language === source.language && other.source.source.provider === source.source.provider);
              return <div key={source.source_id}>
                <Button disabled={busy} aria-pressed={source.source_id === view?.source.source_id}
                  onClick={() => void openSource(target, item)}>
                  <span>Open <bdi>{source.title}</bdi>{sameName && " · #" + (index + 1)}</span>
                  <small>{source.source.provider} · {source.language} · {current_inventory ?
                    current_inventory.chapters.length + " local chapters" : "Inventory unavailable"}</small>
                </Button>
                {sameName && <details><summary>Source details</summary>{source.source.id}</details>}
              </div>;
            })}</div>
            {revisionPending && !view && <p role="status">Checking source…</p>}
          </>}
          {!chosen && !viewError && !editionError && <p role="status">Checking edition…</p>}
        </>}
        <a className="reader-link" href={inboxLink(chosen ? target : undefined)}>Choose a staged book</a>
      </Card>
      {editionError !== null && <p className="form-error" role="alert">{editionError}</p>}
      {viewError !== null && <p className="form-error" role="alert">{viewError}</p>}
      {actionError !== null && <p className="form-error" role="alert">{actionError}</p>}
      {notice !== null && <p className="content-notice" role="status">{notice}</p>}

      {view !== null && (
        <Card>
          <h2>{view.source.title}</h2>
          {!revisionPending && editionContent?.edition.id === view.source.edition_id && isBook(editionContent.edition.kind) && (
            <ReadOriginal view={view} />
          )}
          <details className="source-details"><summary>Source and revision details</summary>
            <p>{view.source.source.provider}/{view.source.source.id} · {view.source.language}</p>
            <p>Revision: {view.source.current_revision ?? "none"} · {view.revisions.length} historical revisions</p>
          </details>
          <p className="content-hint">
            Local library · Published: {currentRevision !== undefined ? `${currentRevision.chapter_count} chapter(s) (current revision)` : "unknown"} ·{" "}
            Downloaded: {view.current_inventory != null ? `${view.current_inventory.chapters.length} chapter(s) (current inventory)` : "unavailable"}
          </p>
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

      {view && <Card>
        <h2>Translation version</h2>
        <p className="content-hint">Save an imported chapter or create an empty machine draft for this revision.</p>
        <div className="content-form">
          <label>Target language<Input aria-label="Translation language" placeholder="Translation language" disabled={savingText}
            value={translationLanguage} onChange={(event) => {
              setTextResult(null);
              setTranslationLanguage(event.target.value);
            }} /></label>
        </div>
        <form onSubmit={(event) => {
          event.preventDefault();
          if (!hasRevision || !translationLanguage.trim() || savingText) return;
          void run(() => createTranslation({
            edition_id: view.source.edition_id, language: translationLanguage.trim(),
            source_id: view.source.source_id,
            source_revision: view.source.current_revision ?? "",
            translator_run_id: `web-${Date.now()}`,
          }), "Translation draft created");
        }} className="content-form">
          <Button size="sm" type="submit" disabled={!hasRevision || !translationLanguage.trim() || savingText}>Create translation draft</Button>
        </form>
        {!hasRevision && (
          <p className="content-hint">A published source revision is required before a draft or an external translation can bind.</p>
        )}
        <form onSubmit={async (event) => {
          event.preventDefault();
          if (!hasRevision || targetChanged || savingText || !translationText.trim() || !translationLanguage.trim()) return;
          const generation = sourceRead.current;
          const edition = view.source.edition_id;
          setSavingText(true);
          setTextResult(null);
          setNotice(null);
          setActionError(null);
          try {
            await importExternalTranslation({
              edition_id: edition,
              provider: view.source.source.provider, source_id: view.source.source.id,
              source_revision: view.source.current_revision ?? "",
              language: translationLanguage.trim(),
              chapters: [{ number: 1, text: translationText }],
            });
            if (generation !== sourceRead.current) return;
            setTextResult({ ok: true, message: "External translation imported" });
            if (displayedEdition.current === edition) void loadEdition(edition);
          } catch (error) {
            if (generation === sourceRead.current) setTextResult({ ok: false, message: errorMessage(error) });
          } finally {
            setSavingText(false);
          }
        }} className="content-form">
          <p id="translation-scope" className="content-hint">
            This form imports chapter 1 only. A different text cannot replace an existing import.
          </p>
          <textarea aria-label="Translated text" aria-describedby="translation-scope" disabled={savingText}
            value={translationText} onChange={event => {
              setTextResult(null);
              if (!translationText.trim()) setTextTarget(currentTarget);
              setTranslationText(event.target.value);
            }} />
          {textResult && <p role={textResult.ok ? "status" : "alert"}
            className={textResult.ok ? "content-notice" : "form-error"}>{textResult.message}</p>}
          {targetChanged && <>
            <p role="alert">The original changed. Review the text before attaching it to this revision.</p>
            <Button size="sm" onClick={() => setTextTarget(currentTarget)}>Use text for this revision</Button>
          </>}
          <Button size="sm" type="submit" disabled={!hasRevision || targetChanged || savingText ||
            !translationText.trim() || !translationLanguage.trim()}>
            {savingText ? "Importing…" : "Import external translation"}
          </Button>
        </form>
      </Card>}

      {editionContent && <Card>
        <h2>Edition content &amp; translations</h2>
        <p className="content-hint">Translation progress includes drafts across languages.</p>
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
          <details className="source-details"><summary>Chapter counts by source</summary>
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
          </ul></details>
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
      </Card>}

      <details className="content-tools">
        <summary>Advanced tools and connections</summary>
        <Card>
          <form onSubmit={(event) => void lookup(event)} className="content-form">
            <Input disabled={busy} aria-label="Provider" placeholder="Provider" value={provider} onChange={event => editIdentity(event.target.value, sourceID)} />
            <Input disabled={busy} aria-label="Source id" placeholder="Source id" value={sourceID} onChange={event => editIdentity(provider, event.target.value)} />
            <Button size="sm" type="submit" disabled={busy}>Find source</Button>
          </form>
          <form onSubmit={(event) => {
            event.preventDefault();
            if (busy) return;
            selectSource(null);
            setTarget(undefined);
            setEditionContent(null);
            void loadEdition(editionLookup);
          }} className="content-form">
            <Input disabled={busy} aria-label="Edition id" placeholder="Edition id" value={editionLookup} onChange={(event) => setEditionLookup(event.target.value)} />
            <Button size="sm" type="submit" disabled={busy}>Load edition</Button>
          </form>
        </Card>
        <ContentInbox
          key={JSON.stringify([provider, sourceID, bindEditionID, editionLookup, view?.source.source_id,
            view?.source.edition_id, view?.source.current_revision])}
          provider={provider.trim()} source={sourceID.trim()} name={importName}
          setName={name => { setNotice(null); setImportName(name); }}
          importing={importing} setImporting={busy => {
            if (busy) { setActionError(null); setNotice(null); }
            setImporting(busy);
          }}
          current={view?.source.source.provider === provider.trim() && view.source.source.id === sourceID.trim()
            ? view.source : undefined}
          onImported={(target, result) => {
            setNotice("Imported revision " + result.revision_id + " (" + result.chapters + " chapter(s))");
            if (view?.source.source.provider === target.provider && view.source.source.id === target.source_id) {
              void refreshPublication(result.revision_id);
            } else if (displayedEdition.current === target.edition_id) {
              void loadEdition(target.edition_id);
            }
          }}
        />
        <Card>
          <h2>Bind a source</h2>
          <p className="content-hint">Binding requires an existing edition and uses the provider and source id from the top form. No identity is inferred from a title.</p>
          <form onSubmit={(event) => {
            event.preventDefault();
            if (!bindLanguage.trim() || !provider.trim() || !bindEditionID.trim() || !sourceID.trim()) return;
            void run(() => bindLibrarySource({
              provider: provider.trim(), source_id: sourceID.trim(),
              edition_id: bindEditionID.trim(), language: bindLanguage.trim(), title: sourceID.trim(),
            }), "Source bound");
          }} className="content-form">
            <Input disabled={busy} aria-label="Edition id to bind" placeholder="Edition id" value={bindEditionID} onChange={(event) => setBindEditionID(event.target.value)} />
            <Input disabled={busy} aria-label="Source language" placeholder="Language (e.g. uk)" value={bindLanguage} onChange={event => setBindLanguage(event.target.value)} />
            <Button size="sm" type="submit" disabled={busy || !bindLanguage.trim()}>Bind source to edition</Button>
          </form>
        </Card>
        <Card className="monitoring-settings" aria-label="Release Watcher settings">
          <h2>Release Watcher</h2>
          <dl>
            {([
              ["Watcher connection", status.watcher_configured],
              ["Watcher event sync", status.watcher_sync_configured],
              ["Narou Downloader", status.narou_downloader_configured],
            ] as const).map(([label, enabled]) => (
              <div key={label}>
                <dt>{label}</dt>
                <dd><Badge tone={enabled ? "info" : "neutral"}>
                  {enabled == null ? "Unknown" : enabled ? "Configured" : "Not configured"}
                </Badge></dd>
              </div>
            ))}
          </dl>
          <p>These local settings do not indicate live activity. A separate download worker can use different settings.</p>
          <p>For the last and next checks, open a book in <a href="/">Library</a> and expand <strong>Sources and monitoring</strong>.
            {" "}See <a href="/activity">Activity</a> for imported events.</p>
        </Card>
      </details>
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
