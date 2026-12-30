import { useEffect, useState, type Dispatch, type SetStateAction } from "react";
import { post } from "../api/client";
import { Button } from "../ui/Button";
import { useNotify } from "../ui/Notifications";
import { getWork, type WorkViewWire } from "../work/workApi";

type Result = {
  status: "matched" | "ambiguous" | "not_found";
  titles_added: number;
  links_added: number;
  cover_saved: boolean;
  partial?: boolean;
};

// Keep the save independent of the provider. A detail page opened during
// lookup can observe the same promise without starting another request.
const pending = new Map<string, Promise<boolean>>();

function useLookup() {
  const notify = useNotify();
  return (work: string, skipCover = false): Promise<boolean> => {
    const active = pending.get(work);
    if (active) return active;
    const request = post<Result>("/artwork/discover-book", { work_id: work, skip_cover: skipCover })
      .then((result) => {
        if (result.status !== "matched") {
          notify({ tone: "error", message: result.status === "ambiguous" ? "Multiple novels match" : "No exact novel match",
            detail: "Book saved. Use Find a cover to choose an image." });
          return false;
        }
        const changes = [
          result.cover_saved && "Cover saved",
          result.titles_added > 0 && result.titles_added + " new titles",
          result.links_added > 0 && result.links_added + " new links",
        ].filter(Boolean);
        if (result.partial) {
          notify({ tone: "error", message: changes.join(" · ") || "No new details saved",
            detail: "Some details could not be added. Any existing cover was kept." });
        } else {
          notify({ tone: "success", message: changes.join(" · ") || "Book details are up to date" });
        }
        return true;
      })
      .catch(() => {
        notify({ tone: "error", message: "Could not update book details", detail: "Your book is saved. Retry from its page." });
        return false;
      })
      .finally(() => pending.delete(work));
    pending.set(work, request);
    return request;
  };
}

export function useBookDiscovery() {
  const [enabled, setEnabled] = useState(true);
  const lookup = useLookup();
  return {
    start(work: string, skipCover = false) { if (enabled) void lookup(work, skipCover); },
    option: <label className="catalog-choice">
      <input type="checkbox" checked={enabled} onChange={e => setEnabled(e.target.checked)} />
      Send book titles to Shikimori on creation to find Russian and English names, cover and adaptations
    </label>,
  };
}

const formats: Record<string, string> = { light_novel: "Ранобэ", novel: "Роман", manga: "Манга", anime: "Аниме" };

export function BookCatalog({ work, update, aliases = false }: {
  work: WorkViewWire; update: Dispatch<SetStateAction<WorkViewWire | null>>; aliases?: boolean;
}) {
  const lookup = useLookup();
  const notify = useNotify();
  const [request, setRequest] = useState(() => pending.get(work.id));
  const links = work.catalog_links?.filter(link =>
    Object.hasOwn(formats, link.kind) && /^https:\/\/shikimori\.io\/(ranobe|mangas|animes)\/[a-z]?[1-9]\d*(-[a-zA-Z0-9_-]+)?$/.test(link.url));
  useEffect(() => {
    if (!request) return;
    let live = true;
    void request.then(async matched => {
      if (live && matched) {
        const next = await getWork(work.id);
        if (live && next.id === work.id) update(current =>
          current && current.id === next.id && current.revision <= next.revision ? next : current);
      }
    }).catch(() => {
      if (live) notify({ tone: "error", message: "Reload to see saved details" });
    }).finally(() => { if (live) setRequest(undefined); });
    return () => { live = false; };
  }, [request, work.id, update, notify]);

  return <section className="book-catalog" aria-label="Shikimori">
    {aliases && work.titles.filter(t => !t.preferred && (t.language === "ru" || t.language === "en"))
      .map(t => <div key={t.id} lang={t.language ?? undefined}>{t.text}</div>)}
    <div className="detail-actions">
      <Button disabled={!!request} onClick={() => setRequest(lookup(work.id))}>
        {request ? "Checking Shikimori…" : "Find titles & adaptations"}
      </Button>
      {links?.map(link => <a key={link.url} className="reader-link" target="_blank" rel="noreferrer"
        href={link.url} title={link.title} aria-label={formats[link.kind] + " · " + link.title}>
        {formats[link.kind]} ↗
      </a>)}
    </div>
    <small>Shikimori · Search by book titles and fill in a missing cover. Saved covers stay in place.</small>
  </section>;
}
