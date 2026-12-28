import type { EditionContentWire, SourceViewWire } from "./contentApi";

export interface BookTarget {
  work: string;
  edition: string;
}

export interface SourceTarget extends BookTarget {
  provider: string;
  source: string;
}

export function contentLink(target: SourceTarget) {
  return "/content?" + new URLSearchParams({ ...target });
}

export function inboxLink(target?: BookTarget) {
  // SourceTarget is assignable to BookTarget. Forward only the two fields
  // supported by the inbox, even when arriving via an existing source.
  const params = new URLSearchParams({ inbox: "1" });
  if (target) {
    params.set("work", target.work);
    params.set("edition", target.edition);
  }
  return "/content?" + params;
}

export function ReturnLinks({ target }: { target: BookTarget }) {
  return <nav className="content-form" aria-label="Book details">
    <a className="reader-link" href={"/works/" + encodeURIComponent(target.work)}>Back to work</a>
    <a className="reader-link" href={"/editions/" + encodeURIComponent(target.edition)}>Open edition</a>
  </nav>;
}

export function matchesEdition(result: EditionContentWire, target: BookTarget) {
  return result.edition.id === target.edition && result.edition.work_id === target.work;
}

export function matchesSource(view: SourceViewWire, target: SourceTarget) {
  return view.source.edition_id === target.edition && view.source.source.provider === target.provider &&
    view.source.source.id === target.source;
}

export type ContentRoute = { inbox: true; target?: BookTarget } | { inbox: false; target?: SourceTarget };

// Only complete, unambiguous contexts may preselect an edition or source.
// The server's edition response must still confirm the relationship.
export function contentRoute(search: string): ContentRoute | undefined {
  const query = new URLSearchParams(search);
  const value = (key: string) => query.get(key) ?? "";
  if (["work", "edition", "provider", "source", "inbox"].some(key => query.getAll(key).length > 1)) return;
  if (query.has("inbox") && value("inbox") !== "1") return;
  const inbox = query.has("inbox");
  if (!["work", "edition", "provider", "source"].some(key => query.has(key))) return { inbox };
  const work = value("work"), edition = value("edition"), provider = value("provider"), source = value("source");
  const valid = (id: string) => /^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$/.test(id);
  if (!valid(work) || !valid(edition)) return;
  if (inbox) {
    if (query.has("provider") || query.has("source")) return;
    return { inbox, target: { work, edition } };
  }
  if (!valid(provider) || !valid(source)) return;
  return { inbox, target: { work, edition, provider, source } };
}
