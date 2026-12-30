import { useEffect, useRef, useState } from "react";
import { Link } from "react-router-dom";
import { Button, Select } from "../ui";
import { Dialog } from "../ui/Dialog";
import { ApiError } from "../api/client";
import { Diff } from "./UndoDialog";
import {
  listProposals,
  decideProposal,
  type Proposal,
  type Decision,
} from "./historyApi";

const labels = {
  pending: "Ждёт решения",
  applied: "Применено",
  rejected: "Отклонено",
  stale: "Устарело",
  expired: "Срок истёк",
};
function date(seconds: number) {
  return new Date(seconds * 1000).toLocaleString("ru");
}
function actor(id: string) {
  return id === "shared_owner"
    ? "Владелец"
    : id.replace("mcp_client/", "MCP · ");
}
function Outcome({ item }: { item: Proposal }) {
  return (
    <>
      <strong>
        №{item.seq} · {labels[item.status]}
      </strong>
      {item.reason === "target_changed" && " · Издание изменилось"}
      {item.reason === "grant_changed" && " · Права автора изменились"}
      {item.status === "applied" && item.receipt && (
        <>
          {" "}
          ·{" "}
          <Link
            to={
              "/history?group_id=" + encodeURIComponent(item.receipt.group_id)
            }
          >
            Правки и отмена группы ({item.receipt.members.length})
          </Link>
        </>
      )}
    </>
  );
}
function Summary({ item }: { item: Proposal }) {
  return (
    <>
      <p>
        Предложил {actor(item.proposer)} · {date(item.created_at)} · Срок до{" "}
        {date(item.expires_at)}
      </p>
      {item.reviewer && item.decided_at && (
        <p>
          Решение · {actor(item.reviewer)} · {date(item.decided_at)}
        </p>
      )}
      <ol className="edit-diff">
        {item.plan.members.map((member, i) => (
          <Diff key={i} member={member} snapshot />
        ))}
      </ol>
    </>
  );
}

export function Proposals() {
  const [status, filter] = useState("");
  const [items, setItems] = useState<Proposal[]>([]);
  const [next, setNext] = useState<number>();
  const [request, load] = useState({ before: 0 });
  const [busy, setBusy] = useState(true);
  const [error, setError] = useState(false);
  const [choice, select] = useState<{ item: Proposal; action: Decision }>();
  const [sending, setSending] = useState(false);
  const [outcome, setOutcome] = useState<Proposal>();
  const [message, setMessage] = useState("");
  const guard = useRef(false);
  useEffect(() => {
    const c = new AbortController();
    setBusy(true);
    setError(false);
    if (!request.before) {
      setItems([]);
      setNext(undefined);
    }
    listProposals(status, request.before, c.signal).then(
      (page) => {
        if (c.signal.aborted) return;
        setItems((prev) =>
          request.before ? [...prev, ...page.items] : page.items,
        );
        setNext(page.next);
        setBusy(false);
      },
      () => {
        if (!c.signal.aborted) {
          setBusy(false);
          setError(true);
        }
      },
    );
    return () => c.abort();
  }, [status, request]);
  function refresh() {
    load({ before: 0 });
  }
  async function confirm() {
    if (guard.current || !choice) return;
    guard.current = true;
    setSending(true);
    setMessage("");
    setOutcome(undefined);
    try {
      const p = await decideProposal(choice.item, choice.action);
      setOutcome(p);
    } catch (err) {
      setMessage(
        err instanceof ApiError && err.code === "conflict"
          ? "Решение уже изменилось. Проверьте актуальный статус."
          : err instanceof ApiError && err.code === "forbidden"
            ? "Проверьте права, паузу и блокировки MCP."
            : "Не удалось получить ответ. Проверьте статус перед повтором.",
      );
    } finally {
      guard.current = false;
      select(undefined);
      setSending(false);
      refresh();
    }
  }
  return (
    <section className="changes-page" lang="ru">
      <div className="changes-event-top">
        <h2>Предложения правок</h2>
        <Link to="/history">История изменений</Link>
      </div>
      <p>
        Пока предложение ждёт решения, книга не меняется. При подтверждении
        проверим, совпадают ли исходные значения.
      </p>
      <div className="changes-filters">
        <label>
          Статус предложения
          <Select
            value={status}
            disabled={sending}
            onChange={(e) => {
              filter(e.target.value);
              setOutcome(undefined);
              setMessage("");
              refresh();
            }}
          >
            <option value="">Все</option>
            {Object.entries(labels).map(([v, l]) => (
              <option key={v} value={v}>
                {l}
              </option>
            ))}
          </Select>
        </label>
        <Button onClick={refresh} disabled={sending || busy}>
          Обновить
        </Button>
      </div>
      {message && <p role="alert">{message}</p>}
      {outcome && (
        <p role="status">
          <Outcome item={outcome} />
        </p>
      )}
      {items.map((item) => (
        <article className="changes-event" key={item.seq}>
          <div>
            <Outcome item={item} />
          </div>
          <Summary item={item} />
          {item.status === "pending" && (
            <div className="changes-links">
              <Button
                disabled={sending || busy}
                onClick={() => select({ item, action: "approve" })}
              >
                Принять
              </Button>
              <Button
                disabled={sending || busy}
                onClick={() => select({ item, action: "reject" })}
              >
                Отклонить
              </Button>
            </div>
          )}
        </article>
      ))}
      {busy ? (
        <p role="status">Загружаем предложения…</p>
      ) : error ? (
        <p role="alert">
          Не удалось загрузить предложения.{" "}
          <Button onClick={() => load({ ...request })}>Повторить</Button>
        </p>
      ) : !items.length ? (
        <p>Предложений нет.</p>
      ) : next ? (
        <Button disabled={sending} onClick={() => load({ before: next })}>
          Ещё предложения
        </Button>
      ) : null}
      <Dialog
        title={
          choice?.action === "approve"
            ? "Применить все правки?"
            : "Отклонить предложение?"
        }
        open={!!choice}
        onClose={() => {
          if (!guard.current) select(undefined);
        }}
        footer={
          <>
            <Button disabled={sending} onClick={() => select(undefined)}>
              Отмена
            </Button>
            <Button
              variant="primary"
              disabled={sending}
              onClick={() => void confirm()}
            >
              {choice?.action === "approve"
                ? "Подтвердить правки"
                : "Подтвердить отказ"}
            </Button>
          </>
        }
      >
        {choice && <Summary item={choice.item} />}
      </Dialog>
    </section>
  );
}
