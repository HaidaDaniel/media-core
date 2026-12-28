import { createContext, useCallback, useContext, useEffect, useRef, useState } from "react";
import type { JSX, ReactNode } from "react";
import { Button } from "./Button";

type Notice = { tone: "success" | "error"; message: string; detail?: string };
type Entry = Notice & { id: number };

const Notify = createContext<(notice: Notice) => void>(() => {});

export function useNotify(): (notice: Notice) => void {
  return useContext(Notify);
}

// Scoped to the signed-in shell so a completed save can report after navigation.
export function Notifications({ children }: { children: ReactNode }): JSX.Element {
  const nextId = useRef(0);
  const [entries, setEntries] = useState<Entry[]>([]);
  const notify = useCallback((notice: Notice) => {
    const entry = { ...notice, id: ++nextId.current };
    setEntries((prev) => [...prev.slice(-2), entry]);
  }, []);
  const dismiss = useCallback((id: number) => {
    setEntries((prev) => prev.filter((item) => item.id !== id));
  }, []);

  return (
    <Notify.Provider value={notify}>
      {children}
      <div className="ui-notifications" aria-live="polite" aria-atomic="false">
        {entries.map((entry) => (
          <Toast key={entry.id} entry={entry} dismiss={dismiss} />
        ))}
      </div>
    </Notify.Provider>
  );
}

function Toast({ entry, dismiss }: { entry: Entry; dismiss: (id: number) => void }): JSX.Element {
  const { id, tone, message, detail } = entry;
  useEffect(() => {
    if (tone === "error") return;
    const timer = window.setTimeout(() => dismiss(id), 5000);
    return () => window.clearTimeout(timer);
  }, [dismiss, id, tone]);

  return (
    <div className={`ui-toast ui-toast-${tone}`} role={tone === "error" ? "alert" : "status"}>
      <span aria-hidden="true">{tone === "success" ? "✓" : "!"}</span>
      <div>
        <strong>{message}</strong>
        {detail && <div className="ui-toast-detail">{detail}</div>}
      </div>
      <Button size="sm" variant="ghost" aria-label="Dismiss notification" onClick={() => dismiss(id)}>
        ×
      </Button>
    </div>
  );
}
