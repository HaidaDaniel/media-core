import { useEffect, useState } from "react";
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
    {sources.map(view => <div key={view.source.source_id} className="content-form">
      <ReadOriginal view={view} />
      <a className="reader-link" href={contentLink({
        work, edition, provider: view.source.source.provider, source: view.source.source.id,
      })}>Open content · {view.source.title} ({view.source.source.provider}/{view.source.source.id})</a>
    </div>)}
    <a className="reader-link" href={inboxLink({ work, edition })}>Attach a staged book</a>
  </div>;
}
