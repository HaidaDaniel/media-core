import { useEffect, useRef, useState, type ReactNode } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { ReaderFrame } from "./ReaderFrame";
import { plainRenderer } from "./PlainRenderer";
import { normalizeReaderLocation, type ReaderLocation, type ReaderRenderer, type ReaderSettings } from "./renderer";
import { ApiError, get } from "../api/client";
import { Button } from "../ui";

interface Contents {
  edition_id: string;
  source: { provider: string; id: string };
  revision: string;
  total: number;
  page: number;
  limit: number;
  toc: { number: number; title?: string }[];
}
interface Chapter extends Contents {
  chapter: number;
  text: string;
  source_sha256: string;
  previous?: number;
  next?: number;
}

function failureMessage(error: unknown) {
  if (error instanceof ApiError) {
    if (error.isUnauthorized) return "Session expired.";
    if (error.code === "not_found") return "Chapter or revision missing.";
  }
  return "Original unavailable. Check library storage and try again.";
}

function pin(data: Contents) {
  return [data.edition_id, data.source.provider, data.source.id, data.revision].map(encodeURIComponent).join("/");
}

function ReaderFailure({ error, retry }: { error: unknown; retry: () => void }) {
  const expired = error instanceof ApiError && error.isUnauthorized;
  const alert = useRef<HTMLDivElement>(null);
  useEffect(() => { alert.current?.focus(); }, []);
  return <div role="alert" tabIndex={-1} ref={alert}>
    <p>{failureMessage(error)}</p>
    {expired ? <a href={window.location.pathname}>Sign in again</a> : <Button onClick={retry}>Retry</Button>}
  </div>;
}

function TableOfContents({ current, endpoint }: { current: Chapter; endpoint: string }) {
  const [page, setPage] = useState(current.page);
  const [result, setResult] = useState<Contents>(current);
  const [error, setError] = useState<unknown>(null);
  const [attempt, setAttempt] = useState(0);
  const loading = result.page !== page;
  const pages = Math.ceil(current.total / current.limit);
  const status = useRef<HTMLSpanElement>(null);

  function turnPage(target: number) {
    // Keep focus inside the open contents before disabling its buttons.
    // Arrow keys must not navigate chapters during a page transition.
    status.current?.focus();
    setPage(target);
  }

  useEffect(() => {
    if (!loading) return;
    const controller = new AbortController();
    get<Contents>(endpoint + "?page=" + page, controller.signal).then(response => {
      if (controller.signal.aborted) return;
      if (pin(response) !== pin(current) || response.page !== page || response.limit !== current.limit) {
        throw new Error("Inconsistent contents");
      }
      setResult(response);
    }).catch(err => { if (!controller.signal.aborted) setError(err); });
    return () => controller.abort();
  }, [page, loading, attempt, endpoint, current]);

  return <details className="reader-toc">
    <summary>Table of contents</summary>
    <nav aria-label="Contents pages">
      <Button disabled={loading || page === 1} onClick={() => turnPage(page - 1)}>Previous page</Button>
      <span role="status" tabIndex={-1} ref={status}>{loading && error === null ? "Loading…" : result.page + " / " + pages}</span>
      <Button disabled={loading || page === pages} onClick={() => turnPage(page + 1)}>Next page</Button>
    </nav>
    {error !== null && <ReaderFailure error={error} retry={() => { status.current?.focus(); setError(null); setAttempt(n => n + 1); }} />}
    {!loading && <ul>{result.toc.map(entry => (
      <li key={entry.number}>
        <Link aria-current={entry.number === current.chapter ? "page" : undefined}
          to={"/read/" + pin(current) + "/" + entry.number}>
          Chapter {entry.number}{entry.title ? " · " + entry.title : ""}
        </Link>
      </li>
    ))}</ul>}
  </details>;
}

function ChapterView({
  current,
  endpoint,
  renderer,
  settings,
  location,
  onLocationChange,
}: {
  current: Chapter;
  endpoint: string;
  renderer: ReaderRenderer;
  settings: ReaderSettings;
  location?: ReaderLocation;
  onLocationChange: (location: ReaderLocation) => void;
}) {
  const navigate = useNavigate();
  const heading = useRef<HTMLHeadingElement>(null);
  const base = "/read/" + pin(current) + "/";
  useEffect(() => {
    heading.current?.focus();
    heading.current?.scrollIntoView?.({ block: "start" });
    const move = (event: KeyboardEvent) => {
      if (event.altKey || event.ctrlKey || event.metaKey || event.shiftKey || event.repeat ||
          event.defaultPrevented || window.getSelection()?.toString() ||
          (event.target instanceof Element && event.target.closest("input,textarea,select,button,details,[contenteditable]"))) return;
      const target = event.key === "ArrowLeft" ? current.previous : event.key === "ArrowRight" ? current.next : undefined;
      if (target) {
        event.preventDefault();
        navigate(base + target);
      }
    };
    window.addEventListener("keydown", move);
    return () => window.removeEventListener("keydown", move);
  }, [base, current, navigate]);

  const title = current.toc.find(item => item.number === current.chapter)?.title;
  const RendererComponent = renderer.Component;
  return <>
    <header>
      <p className="reader-meta">Original · {current.source.provider} / {current.source.id}</p>
      <h1 tabIndex={-1} ref={heading}>Chapter {current.chapter}</h1>
      {title && <p>{title}</p>}
    </header>
    <TableOfContents current={current} endpoint={endpoint} />
    <RendererComponent
      section={{
        editionId: current.edition_id,
        provider: current.source.provider,
        sourceId: current.source.id,
        revision: current.revision,
        chapter: current.chapter,
        title,
        sourceSha256: current.source_sha256,
        text: current.text,
      }}
      previous={current.previous}
      next={current.next}
      settings={settings}
      location={location}
      onLocationChange={onLocationChange}
    />
    <nav aria-label="Chapter navigation">
      {current.previous && <Link to={base + current.previous}>Previous chapter</Link>}
      {current.next ? <Link to={base + current.next}>Next chapter</Link> : <span>End of this revision</span>}
    </nav>
  </>;
}

export function Reader({ renderer = plainRenderer }: { renderer?: ReaderRenderer } = {}) {
  const { edition = "", provider = "", source = "", revision = "", chapter = "" } = useParams();
  const identity = [edition, provider, source, revision].map(encodeURIComponent).join("/");
  const valid = [edition, provider, source].every(value => /^[a-z0-9][a-z0-9._-]{0,63}$/.test(value))
    && /^[0-9a-f]{64}$/.test(revision) && /^[1-9]\d*$/.test(chapter) && Number.isSafeInteger(Number(chapter));
  const endpoint = "/library-browser/editions/" + edition + "/reader/" + provider + "/" + source + "/" + revision;
  const [attempt, setAttempt] = useState(0);
  const request = identity + "/" + chapter + "/" + attempt;
  const [result, setResult] = useState<{ request: string; data?: Chapter; error?: unknown }>();
  const [location, setLocation] = useState<{ request: string; location: ReaderLocation }>();
  const confirmed = useRef<{ identity: string; chapter: number } | null>(null);
  const activeRequest = useRef<string | null>(request);
  // Update during render so a stale renderer callback is rejected even while
  // the previous chapter is being committed away.
  activeRequest.current = request;
  useEffect(() => () => { activeRequest.current = null; }, []);

  useEffect(() => {
    if (!valid) return;
    const controller = new AbortController();
    get<Chapter>(endpoint + "?chapter=" + chapter, controller.signal).then(data => {
      if (controller.signal.aborted) return;
      if (pin(data) !== identity || data.chapter !== Number(chapter) || !/^[0-9a-f]{64}$/.test(data.source_sha256)) {
        throw new Error("Inconsistent chapter");
      }
      if (data.text && data.toc.length) confirmed.current = { identity, chapter: data.chapter };
      setResult({ request, data });
    }).catch(error => { if (!controller.signal.aborted) setResult({ request, error }); });
    return () => controller.abort();
  }, [valid, identity, request, endpoint, chapter]);

  const last = confirmed.current;
  const previous = last && last.identity === identity && last.chapter !== Number(chapter);
  const current = result?.request === request ? result : undefined;

  function renderBody(settings: ReaderSettings): ReactNode {
    if (!valid) return <p role="alert">Invalid chapter link.</p>;
    if (!current) return <p role="status">Loading original…</p>;
    if (!current.data) return <ReaderFailure error={current.error} retry={() => setAttempt(n => n + 1)} />;
    if (!current.data.text || !current.data.toc.length) return <p role="status">No chapters available.</p>;
    const data = current.data;
    const reported = location?.request === request ? location.location : undefined;
    return <ChapterView
      key={request}
      current={data}
      endpoint={endpoint}
      renderer={renderer}
      settings={settings}
      location={reported}
      onLocationChange={next => {
        if (activeRequest.current !== request) return;
        setLocation({ request, location: normalizeReaderLocation(data.text, next) });
      }}
    />;
  }

  return <ReaderFrame>{settings => <>
    {renderBody(settings)}
    {previous && !current?.data &&
      <Link to={"/read/" + identity + "/" + last.chapter}>Return to chapter {last.chapter}</Link>}
  </>}</ReaderFrame>;
}
