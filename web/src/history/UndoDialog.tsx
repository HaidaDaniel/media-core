import { useEffect, useRef, useState } from "react";
import { Link } from "react-router-dom";
import { ApiError, newRequestID } from "../api/client";
import { Button } from "../ui/Button";
import { Dialog } from "../ui/Dialog";
import { useNotify } from "../ui/Notifications";
import {
  proposeEdits,
  previewEdits,
  confirmEdits,
  type Commit,
  type EditMember,
  type EditValue,
  type Intent,
  type Preview,
} from "./historyApi";
import "./history.css";

const reasons: Record<string, string> = {
  stale: "Данные изменились. Обновите страницу и проверьте значения заново.",
  expired: "Время подтверждения истекло. Запросите новый просмотр.",
  already_reversed: "У этой записи уже есть исправление.",
  prior_image_unavailable:
    "Старая обложка недоступна. Выберите изображение на странице книги.",
  artwork_disabled: "Хранилище обложек недоступно.",
  external: "Действие выполнено во внешней системе.",
  partial:
    "Действие выполнено частично. Проверьте результат во внешней системе.",
  uncertain: "Результат внешнего действия неизвестен.",
  not_a_batch: "Эти изменения не были сохранены одним пакетом.",
  separate_command: "Такую правку нужно проверять отдельно.",
  group_too_large: "В группе больше 16 правок.",
  unchanged_member:
    "Одно из значений уже сохранено. Измените только нужное поле отдельно.",
  unsupported: "Для этой записи нет автоматической отмены.",
  manual_relationship: "Проверьте связь на странице произведения.",
  edition_kept: "Удаление издания не поддерживается.",
  missing_catalog_history:
    "Для этой старой записи не сохранены прежние значения.",
  manual_identity: "Проверьте издание вручную.",
  work_in_use: "У произведения есть связанные данные.",
  duplicate_title: "Такое название уже используется.",
  manual_titles: "Проверьте список названий вручную.",
  manual_provider: "Проверьте названия из внешнего каталога.",
  manual_discovery: "Проверьте найденные данные вручную.",
  request_conflict: "Этот запрос уже использован. Проверьте историю.",
};

function problem(error: unknown) {
  if (!(error instanceof ApiError)) return "Не удалось проверить изменения.";
  if (error.isUnauthorized) return "Проверьте сеанс и права на запись.";
  if (error.code === "locked")
    return "Хранилище занято. Повторите проверку позже.";
  if (error.code === "invalid_argument") return "Проверьте введённые значения.";
  return reasons[error.reason ?? ""] ?? "Эта правка сейчас недоступна.";
}

const labels: Record<string, string> = {
  chapter: "Глава",
  volume: "Том",
  page: "Страница",
  percent: "Процент",
  episode: "Серия",
  cleared: "Без оценки",
  visible: "Видна",
  retracted: "Скрыта",
  preferred: "Основное",
  active: "Дополнительное",
  retired: "Снято",
  absent: "Отсутствует",
  not_started: "Не начато",
  in_progress: "В процессе",
  completed: "Завершено",
  paused: "На паузе",
  dropped: "Брошено",
  saved: "В планах",
  none: "Нет",
  unknown: "Неизвестно",
};
const names: Record<string, string> = {
  progress_recorded: "Прогресс",
  progress_retracted: "Возврат прогресса",
  rating_set: "Оценка",
  consumption_set: "Статус",
  intention_set: "Планы",
  metadata_changed: "Сведения об издании",
  titles_changed: "Названия",
  entry_created: "Перенос в архив",
  archived: "Архив",
  unarchived: "Архив",
  note_created: "Заметка",
  note_edited: "Заметка",
  note_retracted: "Заметка",
  tag_attached: "Тег",
  tag_detached: "Тег",
  cover_selected: "Обложка",
  cover_retired: "Обложка",
};
function display(v: EditValue, m: EditMember) {
  if (m.operation.startsWith("cover_"))
    return v.id ? "Обложка · " + v.id.slice(0, 8) : "Без обложки";
  if (["entry_created", "archived", "unarchived"].includes(m.operation))
    return v.archived ? "В архиве" : "В библиотеке";
  if (m.unit && v.value)
    return [
      labels[m.unit] ?? m.unit,
      v.value + (v.total ? " из " + v.total : ""),
      v.progress_label,
    ]
      .filter(Boolean)
      .join(" ");
  if (m.operation === "rating_set" && !v.value) return "Без оценки";
  if (m.operation === "metadata_changed")
    return (
      [v.kind, v.language, v.label].filter(Boolean).join(" · ") || "Не задано"
    );
  if (m.operation.startsWith("tag_") || m.operation === "titles_changed")
    return v.value || "Отсутствует";
  return [
    (v.value && (labels[v.value] ?? v.value)) || "Не задано",
    v.revision != null ? "версия " + v.revision : "",
  ]
    .filter(Boolean)
    .join(" · ");
}

export function Diff({
  member: m,
  snapshot,
}: {
  member: EditMember;
  snapshot?: boolean;
}) {
  const t = m.target;
  return (
    <li>
      <strong>
        {names[m.operation] ?? "Правка"} {t.seq > 0 && "№" + t.seq}
      </strong>
      <div className="changes-links">
        <Link to={"/works/" + encodeURIComponent(t.work_id)}>
          Произведение · {t.work_id.slice(0, 8)}
        </Link>
        {t.edition_id && (
          <Link to={"/editions/" + encodeURIComponent(t.edition_id)}>
            Издание · {t.edition_id.slice(0, 8)}
          </Link>
        )}
      </div>
      <div className="edit-values">
        <div>
          <small>{snapshot ? "На момент предложения" : "Сейчас"}</small>
          {display(m.current, m)}
        </div>
        <span aria-hidden="true">→</span>
        <div>
          <small>{snapshot ? "Предложено" : "Станет"}</small>
          {display(m.restore, m)}
        </div>
      </div>
      {m.comment_changed && <p>Также изменится комментарий к оценке.</p>}
      {m.titles?.map((x) => (
        <p key={x.id}>
          {x.text} · {labels[x.after] ?? x.after} →{" "}
          {labels[x.before] ?? x.before}
        </p>
      ))}
    </li>
  );
}
interface Props {
  intent: Intent;
  onClose: () => void;
  onSaved: (out: Commit) => void;
  onProposed?: (seq: number) => void;
}
export function UndoDialog({ intent, onClose, onSaved, onProposed }: Props) {
  const batch = "edits" in intent,
    group = "group_id" in intent;
  const notify = useNotify();
  const [attempt, reload] = useState(0);
  const [plan, setPlan] = useState<Preview>();
  const [problemText, setProblem] = useState("");
  const [phase, setPhase] = useState<
    "preview" | "ready" | "sending" | "unknown" | "failed"
  >("preview");
  const sending = useRef(false);
  const proposing = useRef(false);
  const key = useRef("");
  const live = useRef(false);
  useEffect(() => {
    live.current = true;
    const controller = new AbortController();
    const { signal } = controller;
    key.current = newRequestID();
    setPlan(undefined);
    setPhase("preview");
    setProblem("");
    previewEdits(intent, signal).then(
      (p) => {
        if (signal.aborted) return;
        setPlan(p);
        if (!p.token || !p.members.length || p.blocked?.length) {
          setProblem("Отмена недоступна для всей группы.");
          setPhase("failed");
          return;
        }
        setPhase("ready");
      },
      (error) => {
        if (!signal.aborted) {
          setProblem(problem(error));
          setPhase("failed");
        }
      },
    );
    return () => {
      live.current = false;
      controller.abort();
    };
  }, [intent, attempt]);

  async function confirm(propose = false) {
    if (
      sending.current ||
      !plan?.token ||
      !(phase === "ready" || phase === "unknown")
    )
      return;
    sending.current = true;
    proposing.current = propose;
    setProblem("");
    setPhase("sending");
    let result: Commit;
    try {
      if (propose && "edits" in intent && onProposed) {
        const item = await proposeEdits(intent.edits, key.current);
        if (!item?.seq) throw new Error("missing proposal");
        notify({
          tone: "success",
          message: "Предложение отправлено на проверку",
        });
        if (live.current) onProposed(item.seq);
        return;
      }
      result = await confirmEdits(intent, plan.token, key.current);
      if (!result?.group_id || !result.members?.length)
        throw new Error("missing receipt");
    } catch (error) {
      sending.current = false;
      if (!live.current) return;
      if (
        !(error instanceof ApiError) ||
        error.status === 0 ||
        error.code === "internal_error" ||
        error.status === 502 ||
        error.status === 504
      ) {
        setPhase("unknown");
        setProblem(
          propose
            ? "Ответ не получен. Проверьте предложения или повторите тот же запрос."
            : "Ответ не получен. Запись могла сохраниться. Повторите тот же запрос или проверьте историю.",
        );
      } else {
        setPhase("failed");
        setProblem(problem(error));
      }
      return;
    }
    notify({
      tone: "success",
      message: batch ? "Глава и оценка сохранены" : "Исправление сохранено",
    });
    if (live.current) onSaved(result);
  }

  function close() {
    if (!sending.current) onClose();
  }
  return (
    <Dialog
      open
      title={
        batch
          ? "Проверка двух правок"
          : group
            ? "Отмена всей группы"
            : "Отмена одной записи"
      }
      onClose={close}
      footer={
        <>
          <Button onClick={close} disabled={phase === "sending"}>
            {phase === "unknown" ? "Закрыть" : "Отмена"}
          </Button>
          {phase === "failed" && !plan?.blocked?.length && (
            <Button onClick={() => reload((a) => a + 1)}>
              Проверить заново
            </Button>
          )}
          {phase === "ready" && batch && onProposed && (
            <Button onClick={() => void confirm(true)}>
              Предложить без сохранения
            </Button>
          )}
          {(phase === "ready" ||
            phase === "unknown" ||
            phase === "sending") && (
            <Button
              variant="primary"
              disabled={phase === "sending"}
              onClick={() =>
                void confirm(phase === "unknown" && proposing.current)
              }
            >
              {phase === "sending"
                ? "Сохраняем…"
                : phase === "unknown"
                  ? "Повторить тот же запрос"
                  : batch
                    ? "Сохранить обе правки"
                    : group
                      ? "Подтвердить отмену группы"
                      : "Подтвердить отмену записи"}
            </Button>
          )}
        </>
      }
    >
      {phase === "preview" && <p role="status">Проверяем изменения…</p>}
      {problemText && <p role="alert">{problemText}</p>}
      {plan?.blocked?.map((item) => (
        <p key={item.seq}>
          №{item.seq} · {names[item.operation] ?? "Действие"}.{" "}
          {reasons[item.reason] ?? reasons.unsupported}
        </p>
      ))}
      {plan?.independent?.length ? (
        <p>
          Можно проверить отдельно в истории:{" "}
          {plan.independent.map((n) => "№" + n).join(", ")}.
        </p>
      ) : null}
      {plan && plan.members.length > 0 && (
        <>
          <p>
            {batch
              ? "Можно сохранить обе правки сразу или отправить их на проверку."
              : group
                ? "В обратном порядке будут исправлены все записи группы."
                : "Будет исправлена только выбранная запись."}{" "}
            Исходные записи останутся в истории.
          </p>
          <ol className="edit-diff">
            {plan.members.map((m, i) => (
              <Diff key={i} member={m} />
            ))}
          </ol>
        </>
      )}
    </Dialog>
  );
}
