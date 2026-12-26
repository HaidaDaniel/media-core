import { useEffect, useState } from "react";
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
  return <a className="reader-link" href={"/read/" + path}>Read original · {source.title} ({source.language})</a>;
}

export function OriginalLinks({ edition }: { edition: string }) {
  const [sources, setSources] = useState<SourceViewWire[]>([]);
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    let live = true;
    libraryEdition(edition).then(result => {
      if (live && result.edition.id === edition) setSources(result.sources);
    }).catch(error => {
      if (live && error?.code !== "config_error") setFailed(true);
    });
    return () => { live = false; };
  }, [edition]);
  if (failed) return <p className="form-error">Originals unavailable. Reload to retry.</p>;
  return sources.map(view => <ReadOriginal key={view.source.source_id} view={view} />);
}
