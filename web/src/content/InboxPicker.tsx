import { useEffect, useRef, useState } from "react";
import { ApiError, newRequestID } from "../api/client";
import "./contentPicker.css";
import { isBook, ReadOriginal } from "../reader/OriginalLinks";
import { Button, Card, Input } from "../ui";
import { getWork } from "../work/workApi";
import { ContentInbox } from "./contentInbox";
import { contentLink, matchesEdition, ReturnLinks, type BookTarget } from "./contentLinks";
import { InboxDestination } from "./InboxDestination";
import {
  bindLibrarySource, libraryEdition, librarySource, listInbox, previewPickedEntry,
  type BindSourceInput, type EditionContentWire, type InboxChoice, type InboxPreviewWire, type SourceWire, type SourceViewWire,
} from "./contentApi";

type Selection = { entry: InboxChoice; preview: InboxPreviewWire };

function errorText(err: unknown, fallback: string) {
  return err instanceof ApiError ? err.message : fallback;
}

export function InboxPicker({ initial }: { initial?: BookTarget }) {
  const [list, setList] = useState<Awaited<ReturnType<typeof listInbox>>>();
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [selection, setSelection] = useState<Selection>();
  const [target, setTarget] = useState(initial);
  const [writing, setWriting] = useState(false);
  const generation = useRef(0);

  async function refresh() {
    if (writing) return;
    const read = ++generation.current;
    setSelection(undefined);
    setError("");
    setList(undefined);
    setLoading(true);
    try {
      const result = await listInbox();
      if (read === generation.current) setList(result);
    } catch {
      if (read === generation.current) setError("The inbox is unavailable. Refresh to retry.");
    } finally {
      if (read === generation.current) setLoading(false);
    }
  }

  useEffect(() => {
    void refresh();
    return () => { generation.current++; };
  }, []);

  async function select(entry: InboxChoice) {
    const read = ++generation.current;
    setError("");
    setLoading(true);
    try {
      const preview = await previewPickedEntry(entry.handle);
      if (read !== generation.current) return;
      if (preview.name !== entry.label || preview.format !== entry.format || preview.preview_id) throw new Error();
      setSelection({ entry, preview });
    } catch (err) {
      if (read === generation.current) setError(errorText(err, "Could not inspect the selection. Refresh the inbox."));
    } finally {
      if (read === generation.current) setLoading(false);
    }
  }

  return <section className="content-page inbox-picker">
    <h1>Local book</h1>
    <div className="content-form">
      <a className="reader-link" href="/content">Back to Content</a>
      {target && <ReturnLinks target={target} />}
    </div>
    <Card>
      <h2>Staged books</h2>
      <p className="content-hint">Choose an item already placed in the library inbox. Imports leave the original file in place.</p>
      {loading && <p role="status">Checking the inbox…</p>}
      {error && <p role="alert">{error}</p>}
      {list && !selection && <>
        {list.truncated && <p role="status">Only the first 64 directory entries were checked. Stage a smaller batch if your book is missing.</p>}
        {!list.entries.length && <p>No available items. Stage a TXT, EPUB, PDF or a chapter directory, then refresh.</p>}
        <ul>{list.entries.map(entry => <li key={entry.handle}>
          <Button disabled={loading} onClick={() => void select(entry)}>
            Choose <bdi style={{ whiteSpace: "break-spaces" }}>{entry.label}</bdi>
          </Button> · {entry.format}
        </li>)}</ul>
      </>}
      {selection && <p><bdi style={{ whiteSpace: "break-spaces" }}>{selection.entry.label}</bdi> · {selection.preview.chapters} chapter(s)
        {selection.preview.title && " · " + selection.preview.title}</p>}
      <div className="content-form">
        <Button disabled={writing} onClick={() => void refresh()}>{selection ? "Change staged book" : "Refresh inbox"}</Button>
        {target && <Button disabled={writing} onClick={() => setTarget(undefined)}>Change edition</Button>}
      </div>
      {writing && <p role="status">Waiting for confirmation…</p>}
    </Card>
    {selection && (target ?
      <InboxAttachment key={JSON.stringify([selection.entry.handle, target.work, target.edition])}
        selection={selection} target={target} busy={writing} setBusy={setWriting} /> :
      <InboxDestination title={selection.preview.title || selection.entry.label}
        language={selection.preview.language || "ja"} onChoose={setTarget} busy={writing} setBusy={setWriting} />)}
  </section>;
}

interface Destination {
  view: EditionContentWire;
  title: string;
  language: string;
}

async function destination(target: BookTarget, selection: Selection): Promise<Destination> {
  const [view, work] = await Promise.all([libraryEdition(target.edition), getWork(target.work)]);
  const edition = view.edition;
  if (!matchesEdition(view, target) || !isBook(edition.kind) || work.id !== target.work || work.archived_at ||
      !work.editions.some(e => e.id === target.edition && e.kind === edition.kind)) throw new Error();
  const titles = edition.titles.length ? edition.titles : work.titles;
  const title = titles.find(t => t.preferred)?.text || titles[0]?.text || selection.entry.label;
  return { view, title, language: selection.preview.language || edition.language || "ja" };
}

function exactBinding(src: SourceWire, input: BindSourceInput) {
  return src.edition_id === input.edition_id && src.source.provider === input.provider &&
    src.source.id === input.source_id && src.title === input.title && src.language === input.language;
}

function InboxAttachment({ selection, target, busy, setBusy }: {
  selection: Selection; target: BookTarget; busy: boolean; setBusy: (active: boolean) => void;
}) {
  const [reload, setReload] = useState(0);
  const [error, setError] = useState("");
  const [book, setBook] = useState<Destination>();
  const [language, setLanguage] = useState("");
  const [source, setSource] = useState<SourceWire>();
  const [revision, setRevision] = useState("");
  const [attempt, setAttempt] = useState<BindSourceInput>();
  const pending = useRef(false);

  useEffect(() => {
    let active = true;
    setError("");
    setBook(undefined);
    setSource(undefined);
    destination(target, selection).then(result => {
      if (active) {
        setBook(result);
        setLanguage(result.language);
      }
    }).catch(() => {
      if (active) setError("This edition is unavailable or does not belong to the selected book. Retry or change edition.");
    });
    return () => { active = false; };
  }, [selection, target, reload]);

  // Adding a local source never rebases an existing provider such as Narou.
  // Recheck the exact target and recover a lost binding response by identity.
  async function bind() {
    if (!book || pending.current || !language.trim()) return;
    pending.current = true;
    setBusy(true);
    setError("");
    const input = attempt ?? { provider: "local", source_id: newRequestID(), edition_id: target.edition,
      language: language.trim(), title: book.title };
    let submitted = false;
    try {
      const fresh = await destination(target, selection);
      const existing = fresh.view.sources.find(v => v.source.source.provider === input.provider && v.source.source.id === input.source_id);
      if (fresh.title !== book.title || fresh.language !== book.language || (existing && !attempt)) {
        setError("The destination changed. Reload the edition and choose again.");
        return;
      }
      if (!existing) {
        const listing = await listInbox();
        if (!listing.entries.some(item => item.handle === selection.entry.handle)) {
          setError("This staged item changed. Choose the file again.");
          return;
        }
      }
      setAttempt(input);
      submitted = !existing;
      const bound = existing?.source ?? await bindLibrarySource(input);
      if (!exactBinding(bound, input)) throw new Error();
      setSource(bound);
      setAttempt(undefined);
    } catch (err) {
      if (!submitted) {
        setError("Could not confirm the edition. Reload and choose the destination again.");
        return;
      }
      try {
        const saved = await librarySource(input.provider, input.source_id);
        if (!exactBinding(saved.source, input)) throw new Error();
        setSource(saved.source);
        setAttempt(undefined);
      } catch {
        if (err instanceof ApiError && err.status === 400) setAttempt(undefined);
        setError(errorText(err, "Could not confirm the local source. Check the edition and try again."));
      }
    } finally {
      pending.current = false;
      setBusy(false);
    }
  }

  if (revision && book && source) return <ImportedBook title={book.title} target={target} source={source} revision={revision} />;

  const copies = book?.view.sources.filter(v => v.source.edition_id === target.edition && v.source.source.provider === "local") ?? [];
  return <>
    {error && <p role="alert">{error}</p>}
    {error && book && <Button disabled={busy} onClick={() => {
      setAttempt(undefined);
      setReload(value => value + 1);
    }}>Reload edition</Button>}
    {!book && (error ? <Button onClick={() => setReload(n => n + 1)}>Retry edition</Button> : <p role="status">Checking edition…</p>)}
    {book && <Card>
      <h2>Destination</h2>
      <p><bdi>{book.title}</bdi> · {book.view.edition.kind} · {book.view.edition.language ?? "unknown language"}</p>
      <details><summary>Edition details</summary>Edition {target.edition}</details>
      {source ? <>
        <p>Local copy · {source.title} · {source.language}</p>
        <details><summary>Local source details</summary>Source {source.source.id}</details>
        <Button disabled={busy} onClick={() => { setSource(undefined); setReload(n => n + 1); }}>Change local source</Button>
      </> : <>
        {copies.length > 0 && <>
          <p>Choose a local copy to update, or create a separate copy. Earlier versions are retained.</p>
          {copies.map(({ source: copy }) =>
            <div key={copy.source_id}><Button disabled={busy || !!attempt} onClick={() => setSource(copy)}>
              Use local copy · {copy.title} · {copy.language} · {copy.source.id}
            </Button></div>)}
        </>}
        <p className="content-hint">Creating a source saves a local binding in the catalog. Text is published only after a separate preview and confirmation.</p>
        <div className="content-form">
          <label>Language<Input aria-label="Local source language" disabled={busy || !!attempt} value={language} onChange={e => setLanguage(e.target.value)} /></label>
          <Button disabled={busy || !language.trim()} onClick={() => void bind()}>{attempt ? "Retry local source" : "Create local source"}</Button>
        </div>
      </>}
    </Card>}
    {source && <ContentInbox key={source.source_id} provider="local" source={source.source.id}
      name={selection.entry.label} handle={selection.entry.handle} current={source}
      importing={busy} setImporting={setBusy} onImported={(_, result) => setRevision(result.revision_id!)} />}

  </>;
}

function ImportedBook({ title, target, source, revision }: {
  title: string; target: BookTarget; source: SourceWire; revision: string;
}) {
  const [view, setView] = useState<SourceViewWire>();
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    let active = true;
    librarySource(source.source.provider, source.source.id).then(next => {
      if (!active) return;
      if (next.source.edition_id !== target.edition || next.source.source_id !== source.source_id ||
          next.source.source.provider !== source.source.provider || next.source.source.id !== source.source.id ||
          next.source.current_revision !== revision || next.current_inventory?.inventory_sha256 !== revision) throw new Error();
      setView(next);
    }).catch(() => { if (active) setFailed(true); });
    return () => { active = false; };
  }, [source, revision, target]);
  return <Card className="inbox-complete">
    <h2>{title}</h2>
    <p role="status">Imported revision saved to the library.</p>
    {view && <ReadOriginal view={view} />}
    {failed && <p role="alert">The local copy changed or could not be read. Open Content to inspect it.</p>}
    <a className="reader-link" href={contentLink({ ...target, provider: "local", source: source.source.id })}>Open imported content</a>
    <details><summary>Publication details</summary>
      <p>Edition {target.edition}</p><p>Source {source.source.id}</p><p>Revision {revision}</p>
    </details>
  </Card>;
}
