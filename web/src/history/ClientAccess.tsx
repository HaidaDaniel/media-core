import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { ApiError } from "../api/client";
import { Button, Select } from "../ui";
import { Dialog } from "../ui/Dialog";
import { useNotify } from "../ui/Notifications";
import {
  getAccess,
  previewAccess,
  confirmAccess,
  type AccessChange,
  type AccessStatus,
  type AccessPreview,
  type ClientRole,
} from "./historyApi";
import "./history.css";

const labels: Record<string, string> = {
  pause: "Приостановить запись через MCP",
  resume: "Возобновить запись через MCP",
  lock: "Запретить правки через MCP",
  unlock: "Разрешить правки через MCP",
  assign: "Изменить профиль",
  issue: "Выдан ключ",
  rotate: "Ключ заменён",
  revoke: "Ключ отозван",
};
const roles: Record<ClientRole, string> = {
  full: "Полный",
  admin: "Администратор",
  reader: "Читатель",
  assistant: "Помощник",
  editor: "Редактор",
};
const roleInfo: Record<ClientRole, string> = {
  full: "Все действия, доступные через MCP, включая управление доступом.",
  admin: "Все действия, доступные через MCP, включая управление доступом.",
  reader: "Чтение без правок.",
  assistant: "Чтение и предложения правок без права их применять.",
  editor:
    "Чтение, личные отметки, закладки и заметки. Каталог и подключения защищены.",
};
function actor(id: string) {
  if (id === "shared_owner") return "Владелец";
  if (id === "local_process") return "Локальная команда";
  return id.startsWith("mcp_client/") ? "MCP · " + id.slice(11, 19) : id;
}

export function ClientAccess({
  work,
  title,
}: {
  work?: string;
  title?: string;
}) {
  const [version, reload] = useState(0);
  const [state, setState] = useState<AccessStatus>();
  const [unavailable, setUnavailable] = useState(false);
  const [message, setMessage] = useState("");
  const [preview, setPreview] = useState<AccessPreview>();
  const [busy, setBusy] = useState(false);
  const [client, pick] = useState("");
  const [profile, assign] = useState<ClientRole>("reader");
  const notify = useNotify();
  useEffect(() => {
    const controller = new AbortController();
    async function load() {
      try {
        const data = await getAccess(work, controller.signal);
        if (!controller.signal.aborted) {
          setState(data);
          setUnavailable(false);
        }
      } catch {
        if (!controller.signal.aborted) {
          setState(undefined);
          setUnavailable(true);
        }
      }
    }
    void load();
    return () => controller.abort();
  }, [work, version]);
  const current = state?.clients?.find((c) => c.id === client);
  const summary = state?.paused
    ? "Запись приостановлена"
    : state?.locked
      ? "Правки запрещены"
      : state
        ? "Запись разрешена"
        : unavailable
          ? "Доступ неизвестен"
          : "Доступ";
  async function act(change?: AccessChange) {
    if (busy) return;
    setBusy(true);
    setMessage("");
    try {
      if (change) {
        const data = await previewAccess(change);
        setPreview(data);
      } else if (preview) {
        await confirmAccess(preview);
        setPreview(undefined);
        setState(undefined);
        reload((n) => n + 1);
        notify({ tone: "success", message: "Настройки доступа MCP сохранены" });
      }
    } catch (err) {
      setPreview(undefined);
      setMessage(
        err instanceof ApiError && err.code === "conflict"
          ? "Настройки изменились. Проверьте их ещё раз."
          : "Не удалось подтвердить изменение. Проверьте текущее состояние.",
      );
      reload((n) => n + 1);
    } finally {
      setBusy(false);
    }
  }
  const change = preview?.change;
  return (
    <details
      className="changes-conditions client-access"
      onToggle={(e) => {
        if (e.currentTarget.open) reload((n) => n + 1);
      }}
    >
      <summary>MCP · {summary}</summary>
      {unavailable && <p role="status">Не удалось проверить доступ MCP.</p>}
      {message && <p role="alert">{message}</p>}
      {!state && (
        <Button
          size="sm"
          onClick={() => {
            setMessage("");
            reload((n) => n + 1);
          }}
        >
          Обновить статус
        </Button>
      )}
      {state && (
        <>
          <p>
            По умолчанию доступ полный. Ограничения действуют только для MCP.
            Через веб можно снять блокировку.
          </p>
          {work ? (
            <div>
              <p>
                {state.locked
                  ? "Произведение защищено от правок."
                  : "Отдельного запрета на правки нет."}{" "}
                {state.paused && "Для всей библиотеки включена пауза."}
              </p>
              <Button
                disabled={busy}
                size="sm"
                onClick={() =>
                  void act({
                    action: state.locked ? "unlock" : "lock",
                    work_id: work,
                  })
                }
              >
                {labels[state.locked ? "unlock" : "lock"]}
              </Button>
            </div>
          ) : (
            <>
              <Button
                disabled={busy}
                size="sm"
                onClick={() =>
                  void act({ action: state.paused ? "resume" : "pause" })
                }
              >
                {labels[state.paused ? "resume" : "pause"]}
              </Button>
              <p>
                Остановить уже поставленную в очередь загрузку здесь нельзя.
              </p>
              {state.locks?.map((id) => (
                <div key={id}>
                  <Link to={"/works/" + id}>Защищено · {id}</Link>
                </div>
              ))}
              {state.more_locks && (
                <p>
                  Показаны первые 100 блокировок. Полный статус доступен на
                  странице каждого произведения.
                </p>
              )}
              {state.clients?.length ? (
                <div className="changes-filters">
                  <label>
                    Подключение
                    <Select
                      value={client}
                      onChange={(e) => pick(e.target.value)}
                    >
                      <option value="">Выберите клиента</option>
                      {state.clients.map((c) => (
                        <option key={c.id} value={c.id}>
                          {roles[c.profile]} · {c.id}
                        </option>
                      ))}
                    </Select>
                  </label>
                  <label>
                    Новый профиль
                    <Select
                      value={profile}
                      onChange={(e) => assign(e.target.value as ClientRole)}
                    >
                      {Object.entries(roles).map(([id, label]) => (
                        <option key={id} value={id}>
                          {label}
                        </option>
                      ))}
                    </Select>
                  </label>
                  <Button
                    disabled={busy || !current || current.profile === profile}
                    size="sm"
                    onClick={() =>
                      void act({ action: "assign", client_id: client, profile })
                    }
                  >
                    Изменить профиль
                  </Button>
                </div>
              ) : (
                <p>
                  Именованных подключений нет. Ключи выдаются только локально.
                </p>
              )}
              {state.more_clients && (
                <p>
                  Показаны первые 100 подключений. Остальные доступны в
                  локальной команде mcp-client list.
                </p>
              )}
            </>
          )}
          {!!state.events?.length && (
            <details>
              <summary>
                История доступа · последние {state.events.length}
              </summary>
              <ol>
                {state.events.map((e) => (
                  <li key={e.seq}>
                    <time>
                      {new Date(e.recorded_at * 1000).toLocaleString("ru")}
                    </time>{" "}
                    · {labels[e.action] ?? e.action} · {actor(e.actor)} (
                    {e.channel})
                    {e.work_id && (
                      <>
                        {" "}
                        · <Link to={"/works/" + e.work_id}>{e.work_id}</Link>
                      </>
                    )}
                    {e.client_id && <> · {e.client_id}</>}{" "}
                    {e.profile && roles[e.profile]}
                  </li>
                ))}
              </ol>
            </details>
          )}
        </>
      )}
      <Dialog
        title="Подтвердить изменение доступа"
        open={!!change}
        onClose={() => {
          if (!busy) setPreview(undefined);
        }}
        footer={
          <>
            <Button disabled={busy} onClick={() => setPreview(undefined)}>
              Отмена
            </Button>
            <Button
              disabled={busy}
              variant="primary"
              onClick={() => void act()}
            >
              Подтвердить
            </Button>
          </>
        }
      >
        {change && (
          <div className="client-access">
            <strong>{labels[change.action]}</strong>
            {change.work_id ? (
              <p>
                {title} · {change.work_id}
              </p>
            ) : change.client_id && change.profile ? (
              <p>
                {change.client_id} · {roles[change.profile]}.{" "}
                {roleInfo[change.profile]}
              </p>
            ) : (
              <p>Изменение касается всех подключений MCP и всей библиотеки.</p>
            )}
            <p>
              Существующие задания продолжат работу. Другие блокировки
              сохранятся.
            </p>
          </div>
        )}
      </Dialog>
    </details>
  );
}
