import { Compare } from "./Compare";
import { BookExport } from "./BookExport";
import { Bookmarks } from "./Bookmarks";
import { positionLink, useReadingPosition, type Pin } from "./anchor";
import { useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { matchesChoice, PublicationLinks, readerQuery, type Choices } from "./Publications";
import { Link, useLocation, useNavigate, useParams } from "react-router-dom";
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
interface Chapter extends Contents, Choices {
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
  return "Chapter unavailable. Check library storage and try again.";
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
    {expired ? <a href={window.location.pathname + window.location.search}>Sign in again</a> : <Button onClick={retry}>Retry</Button>}
  </div>;
}

function TableOfContents({ current, endpoint }: { current: Chapter; endpoint: string }) {
  const { next } = readerQuery(useLocation().search);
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
          to={"/read/" + pin(current) + "/" + entry.number + next}>
          Chapter {entry.number}{entry.title ? " · " + entry.title : ""}
        </Link>
      </li>
    ))}</ul>}
  </details>;
}

function PositionNotice({ position, pin }: { position: ReturnType<typeof useReadingPosition>; pin: Pin }) {
  const comparison = position.comparison;
  const point = (a: Pin & ReaderLocation) => "глава " + a.chapter + ", абзац " + (a.paragraph + 1) +
    ", символ " + (a.offset + 1) + (a.selection ? " · " + a.language + " #" + a.selection : " · оригинал");
  const message = {
    completed: "Глава отмечена как прочитанная",
    missing: "Закладка удалена или относится к другой редакции.",
    historical: "Архивная редакция. Чтобы продолжить с сохранением, откройте новую редакцию со страницы книги.",
    loading: "Загружаем позицию…", ready: "", pending: "Позиция не сохранена", saving: "Сохраняем позицию…",
    saved: "Позиция сохранена", failed: "Сохранение не подтверждено", unavailable: "Позиция недоступна. Сохранение отключено.",
    conflict: "Позиция изменилась или вы вернулись назад. Сохранение приостановлено.",
    relocate: "Текст изменился. Выберите начало главы заново.",
  }[position.state];
  return <div className="reader-meta" aria-live="polite" style={{position:"sticky", top:0, minHeight:"1.6rem", background:"var(--bg)", zIndex:1}}>
    <Bookmarks edition={position.edition} location={position.currentPoint}
      pin={["loading","historical","missing","unavailable","relocate"].includes(position.state) ? undefined : pin} />
    {message && <span>{message}</span>}
    {position.state === "failed" && <Button size="sm" onClick={position.retry}>Повторить сохранение</Button>}
    {position.state === "conflict" && !comparison && <>
      <Button size="sm" onClick={position.compare}>Сверить позицию</Button>
      {position.compareError && <span>Не удалось получить позицию. Повторите сверку.</span>}
    </>}
    {position.state === "conflict" && comparison && <div>
      {comparison.saved.anchor && !comparison.saved.relocation_required &&
        <a href={positionLink(position.edition, comparison.saved.anchor)}>Продолжить с сервера · {point(comparison.saved.anchor)}</a>}
      {comparison.scoped?.anchor && !comparison.scoped.relocation_required &&
        <div><a href={positionLink(position.edition, comparison.scoped.anchor)}>Выбранная версия · {point(comparison.scoped.anchor)}</a></div>}
      {comparison.saved.relocation_required && !comparison.target.relocate ? <p>Текст изменился. Откройте новую редакцию со страницы книги.</p> :
        <p>В этой вкладке · {point(comparison.target.anchor)}. Прогресс может вернуться назад.
          <Button size="sm" onClick={position.confirm}>{comparison.target.complete ?
            "Обновить прогресс и отметить главу прочитанной" : "Сохранить мою позицию"}</Button>
        </p>}
    </div>}
    {position.state === "unavailable" &&
      <Button size="sm" onClick={() => window.location.reload()}>Загрузить сохранённую позицию</Button>}
    {position.state === "relocate" && <Button size="sm" onClick={position.relocate}>Начать главу заново</Button>}
  </div>;
}

function ChapterView({
  current,
  endpoint,
  renderer,
  settings,
}: {
  current: Chapter;
  endpoint: string;
  renderer: ReaderRenderer;
  settings: ReaderSettings;
}) {
  // The keyed chapter instance owns its location. An earlier visit to the
  // same URL has a different setter, even after navigating A → B → A.
  const [location, setLocation] = useState<ReaderLocation>();
  const navigate = useNavigate();
  const { next } = readerQuery(useLocation().search);
  const {hash} = useLocation();
  const start = hash === "#start";
  const bookmark = hash.startsWith("#bookmark=") ? hash.slice(10) : undefined;
  const anchor = useMemo<Pin | undefined>(() => {
    if (!current.chapter_key) return;
    const p = current.translation;
    const original = {
      provider: current.source.provider, source_id: current.source.id, content_revision: current.revision,
      chapter: current.chapter, chapter_key: current.chapter_key, text_sha256: current.source_sha256,
    };
    if (!p) return original;
    if ((p.status === "selected" || p.status === "historical" || (bookmark && (p.status === "stale" || p.status === "removed"))) && p.blob_sha256 && p.selection && p.version_id && p.language) {
      return {...original, text_sha256:p.blob_sha256, selection:p.selection, language:p.language, version_id:p.version_id};
    }
  }, [current, bookmark]);
  const position = useReadingPosition(current.edition_id, anchor, current.text, start, bookmark);
  const heading = useRef<HTMLHeadingElement>(null);
  const base = "/read/" + pin(current) + "/";
  useEffect(() => {
    heading.current?.focus();
    heading.current?.scrollIntoView?.({ block: "start" });
    const move = (event: KeyboardEvent) => {
      if (event.altKey || event.ctrlKey || event.metaKey || event.shiftKey || event.repeat ||
          event.defaultPrevented || window.getSelection()?.toString() ||
          (event.target instanceof Element && event.target.closest("input,textarea,select,button,details,dialog,[contenteditable]"))) return;
      const target = event.key === "ArrowLeft" ? current.previous : event.key === "ArrowRight" ? current.next : undefined;
      if (target) {
        event.preventDefault();
        navigate(base + target + next);
      }
    };
    window.addEventListener("keydown", move);
    return () => window.removeEventListener("keydown", move);
  }, [base, current, navigate, next]);

  const title = current.toc.find(item => item.number === current.chapter)?.title;
  const RendererComponent = renderer.Component;
  return <>
    <header>
      <p className="reader-meta">{current.translation ? "Published translation" : "Original"} · {current.source.provider} / {current.source.id}</p>
      <h1 tabIndex={-1} ref={heading}>Chapter {current.chapter}</h1>
      {title && <p>{title}</p>}
    </header>
    <PublicationLinks data={current} path={base + current.chapter} />
    <Compare current={current} endpoint={endpoint} />
    <BookExport current={current} />
    <TableOfContents current={current} endpoint={endpoint} />
    {anchor && <PositionNotice position={position} pin={anchor} />}
    {position.state !== "loading" && <RendererComponent
      section={{
        editionId: current.edition_id,
        provider: current.source.provider,
        sourceId: current.source.id,
        revision: current.revision,
        chapter: current.chapter,
        title,
        translationLanguage: current.translation?.language,
        sourceSha256: current.source_sha256,
        text: current.text,
      }}
      previous={current.previous}
      next={current.next}
      settings={settings}
      location={location ?? position.initial}
      onLocationChange={(next, intent) => {
        const point = normalizeReaderLocation(current.text, next);
        setLocation(point);
        position.move(point, intent);
      }}
    />}
    {anchor && <Button disabled={!["ready","saved","pending"].includes(position.state)}
      onClick={position.complete}>Отметить главу прочитанной</Button>}
    <nav aria-label="Chapter navigation">
      {current.previous && <Link to={base + current.previous + next}>Previous chapter</Link>}
      {current.next ? <Link to={base + current.next + next}>Next chapter</Link> : <span>End of this revision</span>}
    </nav>
  </>;
}

export function Reader({ renderer = plainRenderer }: { renderer?: ReaderRenderer } = {}) {
  const { edition = "", provider = "", source = "", revision = "", chapter = "" } = useParams();
  const identity = [edition, provider, source, revision].map(encodeURIComponent).join("/");
  const { search, hash, key } = useLocation();
  const valid = readerQuery(search).valid && [edition, provider, source].every(value => /^[a-z0-9][a-z0-9._-]{0,63}$/.test(value))
    && /^[0-9a-f]{64}$/.test(revision) && /^[1-9]\d*$/.test(chapter) && Number.isSafeInteger(Number(chapter));
  const endpoint = "/library-browser/editions/" + edition + "/reader/" + provider + "/" + source + "/" + revision;
  const [attempt, setAttempt] = useState(0);
  const request = identity + "/" + chapter + search + "/" + attempt;
  const [result, setResult] = useState<{ request: string; data?: Chapter; error?: unknown }>();
  const confirmed = useRef<{ identity: string; chapter: number; search: string } | null>(null);

  useEffect(() => {
    if (!valid) return;
    const controller = new AbortController();
    get<Chapter>(endpoint + "?chapter=" + chapter + readerQuery(search).api, controller.signal).then(data => {
      if (controller.signal.aborted) return;
      if (pin(data) !== identity || data.chapter !== Number(chapter) || !matchesChoice(data, readerQuery(search)) ||
          (data.translation?.original_available !== false && !/^[0-9a-f]{64}$/.test(data.source_sha256))) {
        throw new Error("Inconsistent chapter");
      }
      if (data.text && data.toc.length) confirmed.current = { identity, chapter: data.chapter, search };
      setResult({ request, data });
    }).catch(error => { if (!controller.signal.aborted) setResult({ request, error }); });
    return () => controller.abort();
  }, [valid, identity, request, endpoint, chapter, search]);

  const last = confirmed.current;
  const previous = last && last.identity === identity && last.chapter !== Number(chapter);
  const current = result?.request === request ? result : undefined;

  function renderBody(settings: ReaderSettings): ReactNode {
    if (!valid) return <p role="alert">Invalid chapter link.</p>;
    if (!current) return <p role="status">Loading chapter…</p>;
    if (!current.data) return <ReaderFailure error={current.error} retry={() => setAttempt(n => n + 1)} />;
    if (current.data.translation && !current.data.text) return <section aria-label="Translation unavailable">
      <h1>Chapter {chapter}</h1>
      <PublicationLinks data={current.data} path={"/read/" + identity + "/" + chapter} />
    </section>;
    if (!current.data.text || !current.data.toc.length) return <p role="status">No chapters available.</p>;
    return <ChapterView
      key={request + hash + (hash.startsWith("#bookmark=") ? key : "")}
      current={current.data}
      endpoint={endpoint}
      renderer={renderer}
      settings={settings}
    />;
  }

  return <ReaderFrame>{settings => <>
    {renderBody(settings)}
    {previous && !current?.data &&
      <Link to={"/read/" + identity + "/" + last.chapter + last.search}>Return to chapter {last.chapter}</Link>}
  </>}</ReaderFrame>;
}
