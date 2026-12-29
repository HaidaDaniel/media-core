import { useEffect, useRef, useState } from "react";
import { Link } from "react-router-dom";
import { Badge, Button } from "../ui";
import { watchHistory, watchOverview, type WatchHistory, type WatchOverview, type WatchRef } from "./watchApi";
import "./Watch.css";

const results: Record<string, string> = {
  unchanged: "Без изменений", baseline: "Исходный список", ok: "Успешно", error: "Ошибка",
};

function stamp(value: string | null) {
  if (!value || !Number.isFinite(Date.parse(value))) return "Нет данных";
  return <time dateTime={value} title={value}>{new Date(value).toLocaleString("ru-RU", {
    day: "2-digit", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit",
  })}</time>;
}

function Status({ enabled, failed, removed_at }: { enabled: boolean; failed: boolean; removed_at?: string }) {
  if (removed_at) return <Badge tone="neutral">Подписка снята</Badge>;
  return <Badge tone={failed ? "danger" : enabled ? "success" : "neutral"}>
    {enabled ? "Активна" : "На паузе"}{failed && " · ошибка проверки"}
  </Badge>;
}

function Schedule({ removed_at, enabled, next_at }: { removed_at?: string; enabled: boolean; next_at: string | null }) {
  return removed_at ? <div><dt>Дата снятия</dt><dd>{stamp(removed_at)}</dd></div> :
    <div><dt>Следующая проверка</dt><dd>{enabled ? stamp(next_at) : "На паузе"}</dd></div>;
}

function Unavailable({ issue }: { issue?: string }) {
  return <p role="alert" className="watch-warning">
    {issue === "watcher_disabled" ? "Release Watcher не настроен." :
      "Не удалось получить данные Release Watcher. Попробуйте обновить статус."}
  </p>;
}

export function WatchOverviewPage() {
  const [data, setData] = useState<WatchOverview>();
  const [failed, setFailed] = useState(false);
  const [version, setVersion] = useState(0);
  const loading = !data && !failed;
  useEffect(() => {
    const request = new AbortController();
    watchOverview(request.signal).then(result => {
      if (!request.signal.aborted) setData(result);
    }).catch(() => { if (!request.signal.aborted) setFailed(true); });
    return () => request.abort();
  }, [version]);
  return <section className="watch-overview">
    <div className="watch-heading">
      <h1>Release Watcher</h1>
      <Button disabled={loading} onClick={() => { setData(undefined); setFailed(false); setVersion(n => n + 1); }}>
        Обновить статус
      </Button>
    </div>
    {loading && <p role="status">Загружаю подписки…</p>}
    {(failed || data?.issue) && <Unavailable issue={data?.issue} />}
    {data && !data.issue && <>
      <p className="content-hint">Подписок — {data.total}. Время указано в вашем часовом поясе.</p>
      {data.truncated && <p role="status">Показаны первые {data.items.length} из {data.total}.</p>}
      {!data.total && <p>Подписок пока нет.</p>}
      {data.items.map(w => <article key={w.id} className="watch-panel">
        <div className="watch-heading">
          <h2>{w.work_id ? <Link to={"/works/" + encodeURIComponent(w.work_id) + "#watch"}>{w.title || w.source}</Link> : w.title || w.source}</h2>
          <Status {...w} />
        </div>
        <small>{w.source}{!w.work_id && " · Без связи с библиотекой"}</small>
        <dl className="watch-facts">
          <div><dt>Последняя проверка</dt><dd>{stamp(w.checked_at)}</dd></div>
          <Schedule {...w} />
        </dl>
        {w.work_id && <Link className="reader-link" to={"/works/" + encodeURIComponent(w.work_id) + "#watch"}>
          Последняя глава и журнал →
        </Link>}
      </article>)}
    </>}
    <Link className="reader-link" to="/add">Добавить подписку</Link>
  </section>;
}

function WatchLog({ source }: { source: WatchRef }) {
  const [data, setData] = useState<WatchHistory>();
  const [failed, setFailed] = useState(false);
  const [version, setVersion] = useState(0);
  const loading = !data && !failed;
  useEffect(() => {
    const request = new AbortController();
    setData(undefined);
    setFailed(false);
    watchHistory(source, request.signal).then(result => {
      if (request.signal.aborted) return;
      if (result.watch_id !== source.watch_id || result.work_id !== source.work_id ||
        result.source_id !== source.source_id) throw new Error();
      setData(result);
    }).catch(() => { if (!request.signal.aborted) setFailed(true); });
    return () => request.abort();
  }, [version, source]);
  return <section aria-label={"Narou " + source.source_id}>
    <div className="watch-heading">
      <strong>Narou · {source.source_id.toUpperCase()}</strong>
      {data && !data.issue && <Status {...data} />}
      <Button disabled={loading} onClick={() => { setData(undefined); setFailed(false); setVersion(n => n + 1); }}>
        Обновить статус
      </Button>
    </div>
    {loading && <p role="status">Загружаю журнал…</p>}
    {(failed || data?.issue) && <Unavailable issue={data?.issue} />}
    {data && !data.issue && <>
      <dl className="watch-facts">
        <div><dt>Последняя глава в источнике</dt>
          <dd>{data.chapter ? <><strong>№ {data.chapter.number}</strong> {data.chapter.title}
            <small>По данным на {stamp(data.chapter.observed_at)}</small></> : "Нет подтверждённых данных"}</dd>
        </div>
        <div><dt>Последняя проверка</dt><dd>{stamp(data.checked_at)}</dd></div>
        <Schedule {...data} />
        {data.failed && <div><dt>Последняя успешная</dt><dd>{stamp(data.success_at)}</dd></div>}
      </dl>
      <h3>Журнал проверок</h3>
      {!data.scans.length && <p>{data.checked_at || data.success_at || data.failed
        ? "Записи журнала недоступны." : "Проверок пока нет."}</p>}
      <ol className="scan-list">{data.scans.map((scan, i) =>
        <li key={scan.started_at + i}>
          {stamp(scan.finished_at)}
          <span className={scan.result === "error" ? "watch-warning" : ""}>{results[scan.result] ?? "Неизвестный результат"}</span>
          <small>Событий · {scan.events_created}</small>
        </li>)}</ol>
    </>}
  </section>;
}

export function WorkWatchPanel({ sources, expanded }: { sources: WatchRef[]; expanded: boolean }) {
  const [open, setOpen] = useState(expanded);
  const panel = useRef<HTMLElement>(null);
  useEffect(() => {
    if (expanded) panel.current?.scrollIntoView?.({ block: "start" });
  }, [expanded]);
  return <section ref={panel} className="watch-panel work-watch" id="watch" aria-label="Release Watcher">
    <div className="watch-heading">
      <Link to="/watching">Release Watcher</Link>
      <Button aria-expanded={open} onClick={() => setOpen(value => !value)}>
        {open ? "Свернуть журнал" : "Последняя глава и журнал"}
      </Button>
    </div>
    {open && sources.map(source => <WatchLog source={source}
      key={[source.work_id, source.edition_id, source.source_id, source.watch_id].join("/")} />)}
  </section>;
}
