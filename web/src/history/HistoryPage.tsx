import { useEffect, useState, type FormEvent } from "react";
import { Link, useNavigate, useSearchParams } from "react-router-dom";
import { ApiError } from "../api/client";
import { Button, Input, Select } from "../ui";
import {
  getChange,
  listChanges,
  type Change,
  type Detail,
  type HistoryList,
} from "./historyApi";
import "./history.css";
import { Proposals } from "./Proposals";
import { ClientAccess } from "./ClientAccess";
import { UndoDialog } from "./UndoDialog";
import type { Intent } from "./historyApi";

const operations: Record<string, string> = {
  entry_created: "Создание произведения",
  edition_added: "Добавление издания",
  titles_changed: "Изменение названий",
  metadata_changed: "Сведения об издании",
  archived: "Перенос в архив",
  unarchived: "Возврат из архива",
  progress_recorded: "Прогресс чтения",
  progress_retracted: "Отзыв прогресса",
  consumption_set: "Статус",
  intention_set: "Планы",
  rating_set: "Оценка",
  tag_attached: "Добавление тега",
  tag_detached: "Удаление тега",
  note_created: "Создание заметки",
  note_edited: "Правка заметки",
  note_retracted: "Отзыв заметки",
  reference_added: "Добавление ссылки",
  reference_retired: "Удаление ссылки",
  relation_created: "Создание связи",
  relation_confirmed: "Подтверждение связи",
  relation_revoked: "Отзыв связи",
  relation_replaced: "Замена связи",
  origin_created: "Указание первоисточника",
  origin_confirmed: "Подтверждение первоисточника",
  origin_revoked: "Отзыв первоисточника",
  origin_replaced: "Замена первоисточника",
  release_bound: "Привязка релиза",
  release_rebound: "Смена привязки релиза",
  release_revoked: "Отзыв привязки релиза",
  release_imported: "Импорт релиза",
  publication_recorded: "Статус публикации",
  catalog_discovered: "Данные из каталога",
  cover_selected: "Выбор обложки",
  cover_retired: "Снятие обложки",
  source_changed: "Источник книги",
  revision_changed: "Редакция книги",
  translation_changed: "Перевод",
  download_changed: "Загрузка",
  acquisition_policy_changed: "Правила загрузки",
  reading_position_set: "Изменение места чтения",
  chapter_completed: "Завершение главы",
  bookmark_added: "Создание закладки",
  bookmark_retired: "Удаление закладки",
  watch_changed: "Release Watcher",
};
const channels: Record<string, string> = {
  web: "Веб",
  mcp_http: "MCP · HTTP",
  mcp_stdio: "MCP · stdio",
  cli: "Командная строка",
  runtime: "Фоновая служба",
  machine_api: "API",
  unknown: "Канал неизвестен",
};
const actors: Record<string, string> = {
  shared_owner: "Общий владелец",
  system: "Система",
  local_process: "Локальный процесс",
  unknown: "Автор неизвестен",
};
const stages: Record<string, string> = {
  pending: "Ожидает ответа",
  uncertain: "Ответ не получен",
  unverified: "Не подтверждено",
  confirmed: "Подтверждено",
  reconciled: "Сверено",
  rejected: "Отклонено",
  local: "Локально",
  queued: "В очереди",
  started: "Запущено",
  failed: "Ошибка",
  interrupted: "Прервано",
  completed: "Завершено",
  staging_failed: "Сбой подготовки",
  reported: "Получен отчёт",
  superseded: "Заменено",
  promoted: "Подтверждено вручную",
  reset: "Повторная попытка",
  import: "Импорт",
  rollback: "Возврат редакции",
  draft: "Черновик",
  imported_draft: "Импорт черновика",
  selected: "Опубликована глава",
  approved: "Утверждено",
  chapter: "Правка главы",
  bound: "Привязка",
  metadata: "Сведения",
  revision: "Редакция",
  policy: "Настройки",
  url: "Адрес",
  applied: "Сохранено",
  partial: "Частично",
};
const words: Record<string, string> = {
  confirm: "подписка",
  pause: "пауза",
  resume: "возобновление",
  interval: "интервал",
  scan: "проверка",
  disconnect: "отключение",
  reconnect: "подключение",
  paused: "на паузе",
  active: "активно",
  unknown: "неизвестно",
  unavailable: "недоступно",
  detached: "отключено",
  removed: "удалено",
  absent: "отсутствует",
  preferred: "основное",
  retired: "снято",
  completed: "завершено",
  in_progress: "в процессе",
  not_started: "не начато",
  saved: "в планах",
  automatic: "автоматически",
  manual: "вручную",
  queued: "в очереди",
  failed: "ошибка",
  unchanged: "без изменений",
  ok: "готово",
};
function label(map: Record<string, string>, code: string) {
  return Object.hasOwn(map, code) ? map[code] : code;
}
function word(code: string) {
  return label(words, code)
    .replace(/^chapter /, "гл. ")
    .replace(/^page /, "стр. ");
}
function clock(value: string) {
  if (!Number.isFinite(Date.parse(value))) return "—";
  return new Date(value).toLocaleString("ru-RU", {
    dateStyle: "medium",
    timeStyle: "short",
  });
}
function scope(key: string, value: string) {
  return "/history?" + new URLSearchParams({ [key]: value });
}

function Problem({ error, retry }: { error: unknown; retry: () => void }) {
  if (error instanceof ApiError && error.isUnauthorized) {
    return (
      <p role="alert">
        Сеанс истёк. <a href={location.href}>Войти снова</a>
      </p>
    );
  }
  if (error instanceof ApiError && error.code === "invalid_argument") {
    return (
      <p role="alert">
        Проверьте фильтры. <Link to="/history">Сбросить</Link>
      </p>
    );
  }
  return (
    <p role="alert">
      История недоступна.{" "}
      <Button size="sm" onClick={retry}>
        Повторить
      </Button>
    </p>
  );
}

function Details({ seq, eligible }: { seq: number; eligible: boolean }) {
  const [data, setData] = useState<Detail>();
  const [error, setError] = useState<unknown>();
  const [attempt, retry] = useState(0);
  useEffect(() => {
    const controller = new AbortController();
    const { signal } = controller;
    setError(undefined);
    getChange(seq, signal).then(
      (x) => {
        if (!signal.aborted) setData(x);
      },
      (e) => {
        if (!signal.aborted) setError(e);
      },
    );
    return () => controller.abort();
  }, [seq, attempt]);
  if (error) return <Problem error={error} retry={() => retry(attempt + 1)} />;
  if (!data) return <p role="status">Загрузка подробностей…</p>;
  const c = data.change;
  const reasons: Record<string, string> = {
    storage: "Файлы восстанавливаются из резервной копии.",
    external: "Внешнее действие нельзя отменить в журнале.",
    cache_unverified: "Доступность файла обложки не подтверждена.",
    cross_entity: "Изменение затрагивает несколько объектов.",
    retained_history: "Исходная запись сохранена в истории.",
    external_evidence: "Запись получена от внешнего источника.",
  };
  const fields = [
    ["Версия", data.version_id],
    ["Глава", data.number],
    ["Попытка", data.attempt],
    ["Интервал, с", data.interval_seconds],
    ["Результат проверки", data.scan_result],
    ["Запрошено", data.desired],
    ["Наблюдение", data.observed],
    ["Режим", data.mode],
    [
      "Загрузка",
      data.enabled === undefined
        ? undefined
        : data.enabled
          ? "разрешена"
          : "отключена",
    ],
    ["Состояние задания", c.job_id ? c.status : undefined],
    ["Глав", c.item_count || undefined],
    ["Отменяет запись", c.reverses_seq],
    ["Отменено записью", c.reversed_by_seq],
  ] as const;
  return (
    <div className="changes-detail">
      {data.titles.length > 0 && (
        <ul>
          {data.titles.map((t) => (
            <li key={t.target + t.id}>
              <bdi>
                {t.text}
                {t.truncated ? "…" : ""}
              </bdi>{" "}
              · {word(t.before)} → {word(t.after)}
            </li>
          ))}
        </ul>
      )}
      {(data.truncated || data.titles.some((x) => x.truncated)) && (
        <p>Часть названий сокращена.</p>
      )}
      {fields.map(
        ([name, value]) =>
          value !== undefined && (
            <div key={name}>
              {name} · {word(String(value))}
            </div>
          ),
      )}
      <div className="changes-links">
        {c.work_id && (
          <Link to={scope("work_id", c.work_id)}>История произведения</Link>
        )}
        {c.edition_id && (
          <Link to={scope("edition_id", c.edition_id)}>История издания</Link>
        )}
        {c.other_work_id && (
          <Link to={"/works/" + encodeURIComponent(c.other_work_id)}>
            Связанное произведение
          </Link>
        )}
        {c.job_id && (
          <Link to={scope("job_id", c.job_id)}>Все этапы загрузки</Link>
        )}
      </div>
      {!eligible && (
        <p>
          Отмена недоступна.{" "}
          {c.reversed_by_seq
            ? "Запись уже исправлена."
            : c.reverses_seq
              ? "Это уже исправление."
              : (reasons[c.undo_reason ?? ""] ??
                "Для этой записи нет обратной операции.")}
        </p>
      )}
    </div>
  );
}

function summary(value: Change["before"]) {
  if (value.value)
    return /^[0-9a-f]{64}$/.test(value.value)
      ? value.value.slice(0, 10)
      : word(value.value);
  return [value.kind, value.language, value.label].filter(Boolean).join(" · ");
}

const reversible = new Set([
  "entry_created",
  "metadata_changed",
  "titles_changed",
  "archived",
  "unarchived",
  "progress_recorded",
  "progress_retracted",
  "rating_set",
  "tag_attached",
  "tag_detached",
  "consumption_set",
  "intention_set",
  "note_created",
  "note_edited",
  "note_retracted",
  "cover_selected",
  "cover_retired",
]);

function Related({ seq, label }: { seq: number; label: string }) {
  const navigate = useNavigate();
  const [failed, fail] = useState(false);
  const [lookup, go] = useState(false);
  useEffect(() => {
    if (!lookup) return;
    const controller = new AbortController();
    getChange(seq, controller.signal).then(
      (out) => {
        if (!controller.signal.aborted)
          navigate(scope("group_id", out.change.group_id));
      },
      () => {
        if (!controller.signal.aborted) {
          fail(true);
          go(false);
        }
      },
    );
    return () => controller.abort();
  }, [lookup, navigate, seq]);
  return (
    <>
      <Button
        size="sm"
        variant="ghost"
        disabled={lookup}
        onClick={() => go(true)}
      >
        {label} №{seq}
      </Button>
      {failed && <span role="alert">Не удалось открыть запись.</span>}
    </>
  );
}
function EventRow({
  item: c,
  group,
  select,
}: {
  item: Change;
  group: boolean;
  select: (intent: Intent) => void;
}) {
  const eligible =
    c.outcome === "applied" &&
    c.before_known &&
    !c.reversed_by_seq &&
    !c.reverses_seq &&
    reversible.has(c.operation);
  const [open, setOpen] = useState(false);
  const from = summary(c.before),
    to = summary(c.after);
  const stage = c.stage || c.outcome;
  const warn = c.outcome !== "applied" || c.status === "failed";
  const actor = c.actor.startsWith("api_key/")
    ? "Ключ API " + c.actor.slice(8, 16)
    : c.actor.startsWith("mcp_client/") ? "MCP · " + c.actor.slice(11, 19) : label(actors, c.actor);
  return (
    <li className="changes-event">
      <div className="changes-event-top">
        <h3>
          {label(operations, c.operation)}
          {c.action && " · " + word(c.action)}
        </h3>
        <span className={warn ? "changes-status warning" : "changes-status"}>
          {label(stages, stage)}
          {c.outcome === "partial" && c.stage && " · частично"}
        </span>
      </div>
      {(from || to) && (
        <div className="changes-diff">
          {from || "—"} → {to || "—"}
        </div>
      )}
      <div className="changes-meta">
        <time dateTime={c.recorded_at}>{clock(c.recorded_at)}</time>
        <span>
          {label(channels, c.channel)} ·{" "}
          <Link to={scope("actor", c.actor)}>{actor}</Link>
        </span>
        {c.origin === "import" && <span>Импорт</span>}
        {c.archived && <span>В архиве</span>}
      </div>
      <div className="changes-links">
        {c.work_id && (
          <Link to={"/works/" + encodeURIComponent(c.work_id)}>
            Произведение · {c.work_id.slice(0, 8)}
          </Link>
        )}
        {c.edition_id && (
          <Link to={"/editions/" + encodeURIComponent(c.edition_id)}>
            Издание · {c.edition_id.slice(0, 8)}
          </Link>
        )}
        <Link to={scope("group_id", c.group_id)}>
          Группа {c.group_id.slice(0, 6)}
        </Link>
        {c.reverses_seq && (
          <Related seq={c.reverses_seq} label="Исправляет запись" />
        )}
        {c.reversed_by_seq && (
          <Related seq={c.reversed_by_seq} label="Исправлено записью" />
        )}
        {eligible && (
          <Button size="sm" onClick={() => select({ seq: c.seq })}>
            Отменить запись №{c.seq}
          </Button>
        )}
        {group && (
          <Button size="sm" onClick={() => select({ group_id: c.group_id })}>
            Отменить группу
          </Button>
        )}
        <Button
          size="sm"
          aria-expanded={open}
          aria-controls={"change-" + c.seq}
          onClick={() => setOpen(!open)}
        >
          {open ? "Скрыть" : "Подробности"} №{c.seq}
        </Button>
      </div>
      <div id={"change-" + c.seq} hidden={!open}>
        {open && <Details seq={c.seq} eligible={eligible} />}
      </div>
    </li>
  );
}

function Feed({ filters }: { filters: string }) {
  const [page, setPage] = useState<HistoryList>();
  const [intent, select] = useState<Intent>();
  const [path, saved] = useState("");
  const groups = new Map<string, Change[]>();
  for (const item of page?.items ?? []) {
    const list = groups.get(item.group_id) ?? [];
    list.push(item);
    groups.set(item.group_id, list);
  }
  const [cursor, more] = useState("");
  const [attempt, retry] = useState(0);
  const [error, setError] = useState<unknown>();
  const [loading, setLoading] = useState(true);
  useEffect(() => {
    const controller = new AbortController();
    const { signal } = controller;
    setLoading(true);
    setError(undefined);
    listChanges(filters, cursor, signal)
      .then(
        (result) => {
          if (signal.aborted) return;
          setPage((prev) =>
            cursor && prev
              ? { ...result, items: [...prev.items, ...result.items] }
              : result,
          );
        },
        (e) => {
          if (!signal.aborted) setError(e);
        },
      )
      .finally(() => {
        if (!signal.aborted) setLoading(false);
      });
    return () => controller.abort();
  }, [filters, cursor, attempt]);
  return (
    <>
      {page && (
        <p className="changes-note">
          История ведётся с {clock(page.coverage_since)}. Ранние данные неполны.{" "}
          <Link to="/activity">Лента активности</Link>
        </p>
      )}
      {page?.items.length === 0 && (
        <p role="status">Изменений по этим условиям нет.</p>
      )}
      {path && (
        <p role="status">
          Исправление сохранено. <Link to={path}>Открыть исправление</Link>
        </p>
      )}
      {intent && (
        <UndoDialog
          intent={intent}
          onClose={() => select(undefined)}
          onSaved={(result) => {
            select(undefined);
            saved(result.history_path);
            more("");
            retry((a) => a + 1);
          }}
        />
      )}
      <ol className="changes-list">
        {page?.items.map((c) => {
          const members = groups.get(c.group_id)!;
          const group =
            members[0] === c &&
            members.length > 1 &&
            members.some((m) =>
              ["rating_set", "progress_recorded"].includes(m.operation),
            ) &&
            !members.some((m) => m.reverses_seq || m.reversed_by_seq);
          return (
            <EventRow key={c.seq} item={c} group={group} select={select} />
          );
        })}
      </ol>
      {loading ? (
        <p role="status">Загрузка истории…</p>
      ) : error ? (
        <Problem error={error} retry={() => retry(attempt + 1)} />
      ) : page?.next_cursor ? (
        <Button onClick={() => more(page.next_cursor!)}>Показать ещё</Button>
      ) : null}
    </>
  );
}
const scopes: Record<string, string> = {
  work_id: "Произведение",
  edition_id: "Издание",
  group_id: "Группа",
  job_id: "Задание",
};
function localTime(iso: string | null) {
  if (!iso) return "";
  const date = new Date(iso);
  if (!Number.isFinite(date.getTime())) return "";
  return new Date(date.getTime() - date.getTimezoneOffset() * 60000)
    .toISOString()
    .slice(0, 16);
}

export function HistoryPage() {
  const [params, setParams] = useSearchParams();
  const query = params.toString();
  if (params.has("proposals")) return <Proposals />;
  function filter(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const next = new URLSearchParams(params);
    const fields = new FormData(event.currentTarget);
    for (const key of ["type", "channel", "actor", "from", "until"]) {
      const value = String(fields.get(key) ?? "");
      if (!value) next.delete(key);
      else
        next.set(
          key,
          key === "from" || key === "until"
            ? new Date(value).toISOString()
            : value,
        );
    }
    next.delete("cursor");
    setParams(next);
  }
  return (
    <section className="changes-page" lang="ru">
      <div className="changes-event-top">
        <h2>История изменений</h2>
        <Link to="/history?proposals">Предложения правок</Link>
        {query && <Link to="/history">Сбросить фильтры</Link>}
      </div>
      <ClientAccess key={params.get("work_id")} work={params.get("work_id") ?? undefined} />
      <details className="changes-conditions" key={"conditions:" + query}>
        <summary>
          Фильтры
          {["type", "channel", "actor", "from", "until"].some((k) =>
            params.has(k),
          ) &&
            " · " +
              [
                params.get("type") && label(operations, params.get("type")!),
                params.get("channel") &&
                  label(channels, params.get("channel")!),
                params.get("actor") && label(actors, params.get("actor")!),
                params.get("from") && "с " + clock(params.get("from")!),
                params.get("until") && "до " + clock(params.get("until")!),
              ]
                .filter(Boolean)
                .join(" · ")}
        </summary>
        <form className="changes-filters" onSubmit={filter}>
          {(
            [
              ["type", "Действие", operations],
              ["channel", "Канал", channels],
              ["actor", "Автор", actors],
            ] as const
          ).map(([key, name, options]) => (
            <label key={key}>
              {name}
              <Select name={key} defaultValue={params.get(key) ?? ""}>
                <option value="">Все</option>
                {Object.entries(options).map(([value, text]) => (
                  <option key={value} value={value}>
                    {text}
                  </option>
                ))}
                {params.has(key) &&
                  !Object.hasOwn(options, params.get(key)!) && (
                    <option value={params.get(key)!}>{params.get(key)}</option>
                  )}
              </Select>
            </label>
          ))}
          <label>
            С
            <Input
              name="from"
              type="datetime-local"
              defaultValue={localTime(params.get("from"))}
            />
          </label>
          <label>
            До
            <Input
              name="until"
              type="datetime-local"
              defaultValue={localTime(params.get("until"))}
            />
          </label>
          <Button type="submit" variant="primary">
            Применить
          </Button>
        </form>
      </details>
      <div className="changes-links">
        {Object.entries(scopes).map(
          ([key, name]) =>
            params.has(key) && (
              <Button
                size="sm"
                key={key}
                onClick={() => {
                  const next = new URLSearchParams(params);
                  next.delete(key);
                  next.delete("cursor");
                  setParams(next);
                }}
              >
                {name} · {params.get(key)?.slice(0, 8)} ×
              </Button>
            ),
        )}
      </div>
      <Feed key={query} filters={query} />
    </section>
  );
}
