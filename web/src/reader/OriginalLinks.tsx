import { useEffect, useState } from "react";
import { positionLink, readPosition, type ReadingStatus } from "./anchor";
import { contentLink, inboxLink } from "../content/contentLinks";
import { libraryEdition, type SourceViewWire } from "../content/contentApi";

export function isBook(kind: string) {
  return ["book", "web_novel", "light_novel"].includes(kind);
}

// Pin the exact inventory that supplied the first number. The internal row
// ID is never used in the external source part of the URL.
export function ReadOriginal({ view }: { view: SourceViewWire }) {
  const { source, current_inventory: inventory } = view;
  const first = inventory?.chapters[0]?.number;
  if (!inventory || inventory.inventory_sha256 !== source.current_revision || !first) return null;
  const path = [source.edition_id, source.source.provider, source.source.id, source.current_revision, first]
    .map(encodeURIComponent).join("/");
  const label = source.language === "ru" ? "Читать на русском" :
    source.language === "ja" ? "Читать на японском" : "Read original";
  return <a className="reader-link read-book" href={"/read/" + path}>{label} · {source.title} ({source.language})</a>;
}

function ContinueReading({ edition, sources }: { edition: string; sources: SourceViewWire[] }) {
  const [status, setStatus] = useState<ReadingStatus>();
  useEffect(() => {
    let active = true;
    readPosition(edition).then(data => { if (active) setStatus(data); }).catch(() => {});
    return () => { active = false; };
  }, [edition]);
  const a = status?.anchor;
  if (!a) return null;
  const view = sources.find(s => s.source.source.provider === a.provider && s.source.source.id === a.source_id);
  const inventory = view?.current_inventory;
  const first = inventory?.chapters[0]?.number;
  if (!view || !inventory || !first || inventory.inventory_sha256 !== view.source.current_revision) return null;
  const base = "/read/" + [edition, a.provider, a.source_id].map(encodeURIComponent).join("/") + "/";
  const resume = status.relocation_required ?
    {...a, content_revision:inventory.inventory_sha256, selection:undefined, language:undefined} : a;
  return <div className="content-form">
    {status.relocation_required && <span>Текст изменился.</span>}
    {inventory.chapters.some(c => c.number === a.chapter) ?
      <a className="reader-link" href={positionLink(edition, resume)}>
        {status.relocation_required ? "Открыть новую редакцию" : "Продолжить"} · глава {a.chapter}
      </a> : <span>Сохранённая глава недоступна</span>}
    <a className="reader-link" href={base + inventory.inventory_sha256 + "/" + first + "#start"}>С начала</a>
  </div>;
}

export function OriginalLinks({ edition, work }: { edition: string; work: string }) {
  const [sources, setSources] = useState<SourceViewWire[]>([]);
  const [available, setAvailable] = useState(false);
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    let live = true;
    libraryEdition(edition).then(result => {
      if (live) {
        if (result.edition.id !== edition || result.edition.work_id !== work || !isBook(result.edition.kind)) {
          setFailed(true);
          return;
        }
        setSources(result.sources.filter(row => row.source.edition_id === edition));
        setAvailable(true);
      }
    }).catch(error => {
      if (live && error?.code !== "config_error") setFailed(true);
    });
    return () => { live = false; };
  }, [edition, work]);
  if (failed) return <p className="form-error">Originals unavailable. Reload to retry.</p>;
  if (!available) return null;
  return <div>
    <ContinueReading edition={edition} sources={sources} />
    {sources.map(view => <div key={view.source.source_id} className="content-form">
      <ReadOriginal view={view} />
      <a className="reader-link" href={contentLink({
        work, edition, provider: view.source.source.provider, source: view.source.source.id,
      })}>Open content · {view.source.title} ({view.source.source.provider}/{view.source.source.id})</a>
    </div>)}
    <a className="reader-link" href={inboxLink({ work, edition })}>Attach a staged book</a>
  </div>;
}
