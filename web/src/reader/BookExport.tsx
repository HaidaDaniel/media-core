import { useEffect, useRef, useState } from "react";
import { ApiError } from "../api/client";
import { Button } from "../ui";
import type { Choices } from "./Publications";
import { downloadBook, previewBook, type Part, type Plan, type Selection } from "./exportApi";

type Source = Choices & {
  edition_id: string;
  source: { provider: string; id: string };
  revision: string;
  total: number;
};

function problem(error: unknown) {
  if (error instanceof ApiError) {
    if (error.status === 401) return "Сеанс завершён. Войдите снова.";
    if (error.status === 403) return "Разрешение истекло. Проверьте состав заново.";
    if (error.status === 409 || error.status === 404) return "Версия недоступна или изменилась. Обновите страницу.";
    if (error.status === 400) return "Проверьте версию и выберите меньший диапазон.";
  }
  return "Не удалось получить файл. Проверьте подключение и повторите проверку.";
}

function chapter(part: Part) {
  return [part.label, part.title].filter(Boolean).join(" · ");
}

// Reader remounts ChapterView (including the plan) for each new pin.
export function BookExport({ current }: {current: Source}) {
  const { translation, publications = [], edition_id: edition, total } = current;
  const versions = new Map<string, { label: string; language?: string; version_id?: string }>();
  versions.set("", { label: "Оригинал" });
  for (const p of [translation, ...publications]) {
    if (!p?.version_id || !p.language || p.source_sha256 !== current.source_sha256 || versions.has(p.version_id)) continue;
    versions.set(p.version_id, { label: p.language + " #" + p.selection + " · " + p.version_id.slice(0, 10),
      language: p.language, version_id: p.version_id });
  }
  const [id, setId] = useState(translation ? translation.version_id ?? "?" : "");
  const [format, setFormat] = useState<Selection["format"]>("epub");
  const [first, setFirst] = useState("1");
  const [last, setLast] = useState(String(Math.min(total, 128)));
  const [options, setOptions] = useState<Part[]>([]);
  const [missing, setMissing] = useState<string[]>([]);
  const [keys, setKeys] = useState<string[]>();
  const [review, setReview] = useState<{plan: Plan; selection: Selection}>();
  const [rights, setRights] = useState(false);
  const [accept, setAccept] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [result, setResult] = useState("");
  const request = useRef<AbortController | undefined>(undefined);
  useEffect(() => () => request.current?.abort(), []);

  function clear(reset = true) {
    request.current?.abort();
    setBusy(false);
    setReview(undefined);
    setRights(false);
    setAccept(false);
    setError("");
    setResult("");
    if (reset) { setOptions([]); setMissing([]); setKeys(undefined); }
  }

  const version = versions.get(id);
  const valid = Number.isInteger(+first) && Number.isInteger(+last) && +first >= 1 &&
    +last <= total && +last >= +first && +last - +first < 128;
  async function run(download: boolean) {
    if (!version || busy || !valid) return;
    const controller = new AbortController();
    request.current = controller;
    const { signal } = controller;
    setBusy(true);
    setError("");
    setResult("");
    try {
      if (download && review) {
        await downloadBook(edition, review.selection, review.plan, rights, accept, signal);
        if (!signal.aborted) {
          clear(false);
          setResult("Файл передан браузеру. Проверьте загрузки.");
        }
      } else {
        const selection: Selection = { provider: current.source.provider, source_id: current.source.id,
          revision: current.revision, language: version.language, version_id: version.version_id,
          format, first: +first, last: +last, keys: keys && [...keys, ...missing] };
        const plan = await previewBook(edition, selection, signal);
        if (signal.aborted) return;
        setReview({plan, selection});
        if (!keys) { setOptions(plan.chapters); setMissing(plan.omitted.map(o => o.key)); }
        setAccept(false);
        setRights(false);
      }
    } catch (e) {
      if (!signal.aborted) { clear(false); setError(problem(e)); }
    } finally {
      if (!signal.aborted) setBusy(false);
    }
  }

  const { plan } = review ?? {};
  return <details onToggle={e => { if (!e.currentTarget.open) clear(); }}>
    <summary>Скачать книгу</summary>
    <p className="reader-meta">До 128 глав и 8 МиБ. Укажите позиции по порядку чтения, всего {total}.</p>
    <div className="reader-settings">
      <label>Версия для файла
        <select value={id} onChange={e => { clear(); setId(e.target.value); }}>
          {!version && <option value={id} disabled>Версия недоступна</option>}
          {[...versions].map(([key, v]) => <option value={key} key={key}>{v.label}</option>)}
        </select>
      </label>
      <label>Формат файла
        <select value={format} onChange={e => { clear(); setFormat(e.target.value === "txt" ? "txt" : "epub"); }}>
          <option value="epub">EPUB</option><option value="txt">TXT</option>
        </select>
      </label>
      <label>С позиции<input type="number" min="1" max={total} value={first}
        onChange={e => { clear(); setFirst(e.target.value); }} /></label>
      <label>По позицию<input type="number" min="1" max={total} value={last}
        onChange={e => { clear(); setLast(e.target.value); }} /></label>
    </div>
    {!valid && <p role="alert">Выберите от 1 до 128 позиций в пределах книги.</p>}
    {options.length > 0 && <>
      <p>Выберите главы для файла</p>
      {options.map(part => <div key={part.key}><label>
        <input type="checkbox" checked={!keys || keys.includes(part.key)}
          onChange={e => {
            clear(false);
            const selected = new Set(keys ?? options.map(o => o.key));
            if (e.target.checked) selected.add(part.key); else selected.delete(part.key);
            setKeys(options.map(o => o.key).filter(key => selected.has(key)));
          }} /> {chapter(part)}
      </label></div>)}
      {keys && <Button onClick={() => clear()}>Вернуть весь диапазон</Button>}
    </>}
    {busy ? <Button onClick={() => clear(false)}>Отменить</Button> :
      !plan && <Button disabled={!version || !valid || keys?.length === 0}
        onClick={() => void run(false)}>Проверить состав</Button>}
    {plan && <>
      <p><strong>{plan.title}</strong> · {version?.label} · {format.toUpperCase()}</p>
      <p>В файле глав — {plan.chapters.length}</p>
      {plan.omitted.length > 0 && <>
        <p>Нет в этой версии — {plan.omitted.map(chapter).join(", ")}</p>
        {!!plan.token && <p><label><input type="checkbox" checked={accept} disabled={busy}
          onChange={e => setAccept(e.target.checked)} /> Скачать с пропусками</label></p>}
      </>}
      {!plan.token ? <p>Нет опубликованных глав для выгрузки.</p> : <>
        <p><label><input type="checkbox" checked={rights} disabled={busy}
          onChange={e => setRights(e.target.checked)} /> Подтверждаю право на выгрузку</label></p>
        <Button variant="primary" disabled={busy || !rights || (!!plan.omitted.length && !accept)}
          onClick={() => void run(true)}>Скачать {format.toUpperCase()}</Button>
      </>}
    </>}
    {error && <p role="alert">{error}</p>}
    {result && <p role="status">{result}</p>}
  </details>;
}
