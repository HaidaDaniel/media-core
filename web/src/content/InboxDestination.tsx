import { useEffect, useRef, useState } from "react";
import { createWork, resolveAddition, type AdditionPayload, type CreateOptions } from "../add/addApi";
import { ApiError, newRequestID } from "../api/client";
import { listWorks, type LibraryListWire } from "../library/libraryApi";
import { isBook } from "../reader/OriginalLinks";
import { Button, Card, Input, Select } from "../ui";
import type { BookTarget } from "./contentLinks";

type Props = {
  title: string;
  language: string;
  busy: boolean;
  setBusy: (busy: boolean) => void;
  onChoose: (target: BookTarget) => void;
};

const kinds = ["book", "light_novel", "web_novel"];

export function InboxDestination(props: Props) {
  const [creating, setCreating] = useState(false);
  const [query, setQuery] = useState(props.title);
  return <Card>
    <h2>Choose an edition</h2>
    <div className="content-form">
      <Button aria-pressed={!creating} disabled={props.busy} onClick={() => setCreating(false)}>Existing edition</Button>
      <Button aria-pressed={creating} disabled={props.busy} onClick={() => setCreating(true)}>New book</Button>
    </div>
    {creating ? <NewBook {...props} find={text => { setQuery(text); setCreating(false); }} /> :
      <EditionSearch initial={query} onChoose={props.onChoose} />}
  </Card>;
}

export function EditionSearch({ initial, onChoose, disabled }: { initial: string; onChoose: Props["onChoose"]; disabled?: boolean }) {
  const [query, setQuery] = useState(initial);
  const [page, setPage] = useState<LibraryListWire>();
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const generation = useRef(0);
  useEffect(() => () => { generation.current++; }, []);

  async function search(cursor?: string) {
    const read = ++generation.current;
    setLoading(true);
    setError("");
    try {
      const results = await listWorks({ query: query.trim(), kind: kinds, limit: 10, sort: "title", cursor });
      if (read === generation.current) setPage(results);
    } catch {
      if (read === generation.current) setError("Search failed. Retry this page.");
    } finally {
      if (read === generation.current) setLoading(false);
    }
  }

  return <>
    <form className="content-form" onSubmit={event => { event.preventDefault(); void search(); }}>
      <label>Book title or keyword<Input aria-label="Search book titles" placeholder="Title or alias" disabled={disabled} value={query} onChange={e => {
        generation.current++;
        setLoading(false);
        setError("");
        setPage(undefined);
        setQuery(e.target.value);
      }} /></label>
      <Button variant="primary" type="submit" disabled={disabled || loading}>Search books</Button>
    </form>
    {loading && <p role="status">Searching…</p>}
    {error && <p role="alert">{error}</p>}
    {page && <>
      <p className="content-hint">{page.total ? "Select the exact edition. No source will change yet." : "No matching books. Try a shorter title or create a book."}</p>
      <ul>{page.items.map(item => {
        const editions = item.editions.filter(e => isBook(e.kind) && item.matched_edition_ids.includes(e.id));
        const title = item.titles.find(t => t.preferred)?.text ?? item.titles[0]?.text ?? "Untitled";
        return <li key={item.work_id}>
          <a className="reader-link" href={"/works/" + encodeURIComponent(item.work_id)}>{title}</a>
          {editions.map((e, i) =>
            <div key={e.id}>
              <Button disabled={disabled || loading} onClick={() => onChoose({ work: item.work_id, edition: e.id })}>
                Choose {title} · {e.kind.replace("_", " ")} · {e.language ?? "unknown language"}
                {editions.some(other => other !== e && other.language === e.language && other.kind === e.kind) && " · #" + (i + 1)}
              </Button>
              {editions.length > 1 && <details><summary>Edition details</summary>
                <a href={"/editions/" + encodeURIComponent(e.id)}>Review edition {i + 1}</a> · {e.id}
              </details>}
            </div>)}
        </li>;
      })}</ul>
      {page.next_cursor && <Button disabled={disabled || loading} onClick={() => void search(page.next_cursor!)}>Next results</Button>}
    </>}
  </>;
}

interface Creation {
  payload: AdditionPayload;
  options: CreateOptions;
}

// Check and create are separate actions. A lost response must retain the
// complete decision (including candidate token) and exact request id.
function NewBook({ title: initialTitle, language: initialLanguage, onChoose, busy, setBusy, find }:
  Props & { find: (text: string) => void }) {
  const [title, setTitle] = useState(initialTitle);
  const [language, setLanguage] = useState(initialLanguage);
  const [kind, setKind] = useState("book");
  const [choice, setChoice] = useState<Creation>();
  const [candidates, setCandidates] = useState<string[]>([]);
  const [error, setError] = useState("");
  const [uncertain, setUncertain] = useState(false);
  const pending = useRef(false);

  function invalidate() {
    setChoice(undefined);
    setCandidates([]);
    setError("");
    setUncertain(false);
  }

  async function check() {
    if (pending.current || !title.trim() || !language.trim()) return;
    pending.current = true;
    invalidate();
    setBusy(true);
    const payload: AdditionPayload = {
      titles: [{ text: title.trim(), language: language.trim(), kind: "original", preferred: true, provenance: "manual" }],
      references: [], kind, language: language.trim(),
    };
    try {
      const resolution = await resolveAddition(payload);
      const options: CreateOptions = { requestId: newRequestID() };
      if (resolution.outcome === "candidates" && resolution.candidate_token) {
        options.choice = "create_distinct";
        options.candidateToken = resolution.candidate_token;
        setCandidates([...new Set((resolution.candidates ?? []).map(c => c.work_id))]);
      } else if (resolution.outcome !== "ready") {
        setError("Check existing editions for this title before continuing.");
        return;
      }
      setChoice({ payload, options });
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "Could not check the catalog. Try again.");
    } finally {
      pending.current = false;
      setBusy(false);
    }
  }

  async function create() {
    if (!choice || pending.current) return;
    pending.current = true;
    setBusy(true);
    setError("");
    try {
      const result = await createWork(choice.payload, choice.options);
      if (!result.work_id || !result.edition_id || !result.created) throw new Error();
      onChoose({ work: result.work_id, edition: result.edition_id });
    } catch (err) {
      if (err instanceof ApiError && err.status >= 400 && err.status < 500 && !err.retryable) {
        invalidate();
        setError(err.message + " Check for matches again.");
      } else {
        setUncertain(true);
        setError("Book creation is unconfirmed. Retry the same request or check the catalog before changing the details.");
      }
    } finally {
      pending.current = false;
      setBusy(false);
    }
  }

  return <>
    <p className="content-hint">Create a catalog entry first. Importing the text is a separate confirmation.</p>
    <form className="inbox-fields" onSubmit={e => { e.preventDefault(); if (!uncertain) void check(); }}>
      <label>Book title<Input aria-label="Book title" disabled={busy || uncertain} value={title} onChange={e => { invalidate(); setTitle(e.target.value); }} /></label>
      <label>Language<Input aria-label="Book language" disabled={busy || uncertain} value={language} onChange={e => { invalidate(); setLanguage(e.target.value); }} /></label>
      <label>Format<Select aria-label="Book kind" disabled={busy || uncertain} value={kind} onChange={e => { invalidate(); setKind(e.target.value); }}>
        {kinds.map(k => <option key={k} value={k}>{k.replace("_", " ")}</option>)}
      </Select></label>
      <Button type="submit" disabled={busy || uncertain || !title.trim() || !language.trim()}>Check for matches</Button>
    </form>
    {error && <p role="alert">{error}</p>}
    {choice?.options.choice && <>
      <p role="status">Possible matches. Select an existing edition or explicitly create a distinct book.</p>
      {candidates.map(id => <div key={id}><a className="reader-link" href={"/works/" + encodeURIComponent(id)}>Review work {id}</a></div>)}
      <Button disabled={busy} onClick={() => find(title.trim())}>Search this title</Button>
    </>}
    {choice && <Button variant="primary" disabled={busy} onClick={() => void create()}>
      {uncertain ? "Retry book creation" : choice.options.choice ? "Create a distinct book" : "Create book"}
    </Button>}
  </>;
}
