import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { get } from "../api/client";
import { Button } from "../ui";
import { matchesChoice, readerQuery, type Choices, type Publication } from "./Publications";
import "./comparison.css";

type Page = Choices & {
  edition_id: string;
  revision: string;
  source: {provider: string; id: string};
  chapter: number;
  source_sha256: string;
  text: string;
};

export function sameChapter(current: Page, other: Page, choice?: Publication) {
  if (!current.chapter_key || other.chapter_key !== current.chapter_key || !other.text ||
      current.revision !== other.revision || current.chapter !== other.chapter ||
      other.edition_id !== current.edition_id || current.source.provider !== other.source.provider ||
      current.source.id !== other.source.id || current.source_sha256 !== other.source_sha256) return false;
  if (!choice) return !other.translation;
  return choice.source_sha256 === current.source_sha256 &&
    matchesChoice(other, readerQuery("?language=" + encodeURIComponent(choice.language) + "&selection=" + choice.selection)) &&
    other.translation?.version_id === choice.version_id && other.translation.blob_sha256 === choice.blob_sha256;
}

function OtherText({ current, endpoint, choice }: { current: Page; endpoint: string; choice?: Publication }) {
  const [data, setData] = useState<Page | null>();
  const [attempt, setAttempt] = useState(0);
  useEffect(() => {
    const request = new AbortController();
    const query = new URLSearchParams({chapter: String(current.chapter)});
    if (choice) {
      query.set("language", choice.language);
      query.set("selection", String(choice.selection));
    } else {
      query.set("translations", "1");
    }
    get<Page>(endpoint + "?" + query, request.signal).then(next => {
      if (!request.signal.aborted) setData(sameChapter(current, next, choice) ? next : null);
    }).catch(() => { if (!request.signal.aborted) setData(null); });
    return () => request.abort();
  }, [attempt, current, endpoint, choice]);

  if (data === undefined) return <span role="status">Загружаем второй текст…</span>;
  if (!data) return <>
    <p role="alert">Второй текст недоступен или относится к другой главе.</p>
    <Button onClick={() => { setData(undefined); setAttempt(a => a + 1); }}>Повторить</Button>
  </>;
  return <div lang={choice?.language}>{data.text}</div>;
}

function label(p?: Partial<Publication>) {
  return p ? p.language + " #" + p.selection + " · " + p.version_id?.slice(0, 10) : "Оригинал";
}

export function Compare({ current, endpoint }: {current: Page; endpoint: string}) {
  const [open, setOpen] = useState(false);
  const [second, setSecond] = useState(false);
  const dialog = useRef<HTMLDialogElement>(null);
  const active = current.translation;
  const choices = (current.publications ?? []).filter(p => p.source_sha256 === current.source_sha256 &&
    p.version_id !== active?.version_id);
  const [selection, setSelection] = useState(choices[0]?.selection ?? 0);
  const choice = choices.find(p => p.selection === selection);
  useLayoutEffect(() => {
    const root = document.documentElement;
    const modal = dialog.current;
    if (!open || !modal) return;
    const previous = root.style.overflow;
    root.style.overflow = "hidden";
    modal.showModal();
    return () => { root.style.overflow = previous; };
  }, [open]);

  if (!current.chapter_key || (!active && !choices.length)) return null;
  return <>
    <Button size="sm" onClick={() => { setSecond(false); setOpen(true); }}>Сравнить версии</Button>
    {open && <dialog className="reader-compare" ref={dialog} aria-label="Сравнение версий"
      onClose={() => setOpen(false)}>
      <div className="reader-settings">
        <div>Глава {current.chapter} · {label(active)}</div>
        <label>Сравнить с
          <select value={selection} onChange={e => { setSelection(Number(e.target.value)); setSecond(true); }}>
            {choices.map(p => <option key={p.selection} value={p.selection}>{label(p)}</option>)}
            {active && <option value={0}>Оригинал</option>}
          </select>
        </label>
        <Button onClick={() => dialog.current?.close()}>Выйти из сравнения</Button>
      </div>
      <div className="reader-compare-switch">
        <Button aria-pressed={!second} onClick={() => setSecond(false)}>Первый текст</Button>
        <Button aria-pressed={second} onClick={() => setSecond(true)}>Второй текст</Button>
      </div>
      <div className="reader-compare-pages">
        <section aria-label="Открытая версия" data-active={!second} tabIndex={0}>
          <div lang={active?.language}>{current.text}</div>
        </section>
        <section key={selection} aria-label="Версия для сравнения" data-active={second} tabIndex={0}>
          <OtherText current={current} endpoint={endpoint} choice={choice} />
        </section>
      </div>
    </dialog>}
  </>;
}
