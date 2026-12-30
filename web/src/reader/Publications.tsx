import { useState } from "react";
import { get } from "../api/client";
import { Button } from "../ui";
import type { SourceViewWire } from "../content/contentApi";

export interface Publication {
  language: string;
  selection: number;
  layer: string;
  source_sha256: string;
  version_id: string;
  historical: boolean;
  blob_sha256: string;
}
const messages = {
  stale: "Stale translation. The original has changed.",
  removed: "The original chapter was removed.",
  pending: "Translation pending publication.",
  missing: "No published translation in this language.",
  historical: "Earlier publication",
  selected: "Current publication",
};
export interface Choices {
  chapter_key?: string;
  source_sha256?: string;
  publications?: Publication[];
  more_publications?: boolean;
  translation?: Partial<Publication> & {
    chapter_key: string;
    original_available: boolean;
    status: keyof typeof messages;
  };
}

const languagePattern = /^[A-Za-z]{2,8}(-[A-Za-z0-9]{1,8})*$/;
export function readerQuery(search: string) {
  const q = new URLSearchParams(search);
  const language = q.get("language");
  const selection = q.get("selection");
  const key = q.get("key");
  const valid = Array.from(q.keys()).every(k => ["language", "selection", "key"].includes(k) && q.getAll(k).length === 1)
    && (language === null || (languagePattern.test(language) && language.length <= 35))
    && (selection === null || (!!language && /^[1-9]\d*$/.test(selection) && Number.isSafeInteger(+selection)))
    && (key === null || !!key);
  const next = language ? "?language=" + language : "";
  return { valid, language, selection, key, next,
    api: language ? "&language=" + language + (selection ? "&selection=" + selection : "") : "&translations=1" };
}

export function matchesChoice(data: Choices & { text?: string }, query: ReturnType<typeof readerQuery>) {
  if (query.key && data.chapter_key !== query.key) return false;
  const p = data.translation;
  if (!query.language) return !p;
  if (!p || !data.chapter_key || p.chapter_key !== data.chapter_key || !Object.hasOwn(messages, p.status)) return false;
  if (query.selection && p.selection !== Number(query.selection)) return false;
  if (p.selection != null && p.language !== query.language) return false;
  if (!data.text) return !["selected", "historical"].includes(p.status);
  return (p.status === "selected" || (!!query.selection && p.status !== "pending" && p.status !== "missing"))
    && !!p.version_id && !!p.selection && p.original_available && p.source_sha256 === data.source_sha256
    && /^[a-f0-9]{64}$/.test(p.blob_sha256 ?? "");
}

export function PublicationLinks({ data, path }: {data: Choices; path: string}) {
  const { translation: active, publications = [], chapter_key: key } = data;
  const suffix = key ? "?" + new URLSearchParams({ key }) : "";
  return <>
    {active && <p className="reader-meta">{messages[active.status]}
      {active.selection && <> · {active.language} #{active.selection} · {active.layer} · {active.version_id?.slice(0, 10)}</>}
    </p>}
    {active?.original_available && <a className="reader-link" href={path + suffix}>Read original</a>}
    {!!publications.length && key && <details>
      <summary>Published translations ({publications.length}{data.more_publications ? "+" : ""})</summary>
      <ul>{publications.map(p => {
        const label = p.language + " #" + p.selection + " · " + p.layer + (p.historical ? " · earlier" : " · current");
        return <li key={p.selection}>{p.source_sha256 !== data.source_sha256 ? label + " · stale for this original" :
          <a className="reader-link" aria-current={p.selection === active?.selection ? "page" : undefined}
            href={path + suffix + "&language=" + encodeURIComponent(p.language) + "&selection=" + p.selection}>{label}</a>}
        </li>;
      })}</ul>
      {data.more_publications && <p>Showing the 50 most recent publications.</p>}
    </details>}
  </>;
}

// Resolve a chapter only on demand. Loading Content never downloads an entire book.
export function PublishedChapters({ view }: {view: SourceViewWire}) {
  const { source, current_inventory: inventory } = view;
  const first = inventory?.chapters[0]?.number;
  const [chapter, setChapter] = useState(String(first ?? ""));
  const [result, setResult] = useState<{chapter: string; data?: Choices; failed?: boolean}>();
  if (!inventory || inventory.inventory_sha256 !== source.current_revision || !first) return null;
  const pin = [source.source.provider, source.source.id, source.current_revision].map(encodeURIComponent).join("/");
  const known = inventory.chapters.some(c => String(c.number) === chapter);
  const current = result?.chapter === chapter ? result : undefined;
  const path = "/read/" + encodeURIComponent(source.edition_id) + "/" + pin + "/" + chapter;
  async function load() {
    const request = {chapter};
    setResult(request);
    try {
      const data = await get<Choices & {edition_id: string; source: {provider: string; id: string}; revision: string; chapter: number}>(
        "/library-browser/editions/" + encodeURIComponent(source.edition_id) + "/reader/" + pin + "?chapter=" + chapter + "&translations=1");
      if (data.edition_id !== source.edition_id || data.source.provider !== source.source.provider || data.source.id !== source.source.id ||
        data.revision !== source.current_revision || data.chapter !== Number(chapter) || !data.chapter_key) throw new Error();
      setResult(prev => prev === request ? { chapter, data } : prev);
    } catch {
      setResult(prev => prev === request ? { chapter, failed: true } : prev);
    }
  }
  return <div>
    <label>Translation chapter <input inputMode="numeric" size={6} value={chapter} onChange={e => { setChapter(e.target.value); setResult(undefined); }} /></label>
    <Button size="sm" disabled={!known} onClick={() => void load()}>Find published translations</Button>
    {!known && <p>Choose a downloaded chapter number.</p>}
    {current?.failed ? <p role="alert">Could not load publications. Try again.</p> :
      current?.data ? current.data.publications?.length ? <PublicationLinks path={path} data={current.data} /> :
        <p role="status">No published translations for this chapter.</p> : current && <p role="status">Checking publications…</p>}
  </div>;
}
