// The daily library screen. All filter, sort and search state lives in the
// URL, so a refresh or a back step restores the exact listing; the search
// input is debounced before it touches the URL, and an obsolete response can
// never overwrite a newer one (logical cancellation by generation counter).
// The prior list and count stay visible until a response succeeds, so a
// failed first load shows the error alone and a failed change or page load
// keeps the prior list and count intact beside the error and a retry.
import { useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import type { JSX } from "react";
import { useLocation, useNavigate, useNavigationType, useSearchParams } from "react-router-dom";
import { ApiError } from "../api/client";
import type { ArtworkView } from "../artwork/artworkApi";
import { FindMissingCovers } from "../artwork/FindMissingCovers";
import { Button, EmptyState, Input, Select, Skeleton } from "../ui";
import { editionConsumption, listWorks, type WorkCardWire } from "./libraryApi";
import { WorkCardView } from "./WorkCardView";

// Only remember the viewport and loaded range for recent history entries.
// Fetch the cards again on return, including any edits made in the detail view.
type ReturnPoint = { count: number; work: string; top: number; href: string; filtersOpen: boolean };
const returnPoints = new Map<string, ReturnPoint>();
const MAX_RETURN_POINTS = 20;

const SEARCH_DEBOUNCE_MS = 250;
const LIMITS = [10, 30, 50, 100];
const DEFAULT_LIMIT = 30;
const KINDS = [
  "manga",
  "manhwa",
  "manhua",
  "web_novel",
  "light_novel",
  "book",
  "anime",
  "movie",
  "tv",
  "game",
  "visual_novel",
  "other",
  "unknown",
];
const CONSUMPTIONS = [
  "not_started",
  "in_progress",
  "paused",
  "completed",
  "dropped",
  "unknown",
];
const INTENTIONS = ["none", "interested", "saved", "planned", "not_interested"];
const MIN_RATINGS = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10];
const SORTS = ["title", "created_at", "updated_at", "rating"];
// A short, scrollable strip of the most common media types. The Medium select
// below keeps every valid kind available.
const QUICK_KINDS = ["manga", "anime", "book", "manhwa", "web_novel", "manhua", "movie", "tv"];

function setFilter(params: URLSearchParams, name: string, value: string) {
  if (value) params.set(name, value);
  else params.delete(name);
}

function errorMessage(err: unknown): string {
  return err instanceof ApiError ? err.message : "the library could not be loaded";
}

function applyCoverPicks(cards: WorkCardWire[], picks: ReadonlyMap<string, ArtworkView>): WorkCardWire[] {
  if (picks.size === 0) return cards;
  return cards.map((card) => {
    const artwork = picks.get(card.work_id);
    return artwork ? { ...card, artwork } : card;
  });
}

export function LibraryPage(): JSX.Element {
  const { key } = useLocation();
  const navigation = useNavigationType();
  const navigate = useNavigate();
  const searchBox = useRef<HTMLInputElement>(null);
  const filterButton = useRef<HTMLButtonElement>(null);
  const [filtersOpen, setFiltersOpen] = useState(() => returnPoints.get(key)?.filtersOpen ?? false);
  const [params, setParams] = useSearchParams();
  const query = params.get("query") ?? "";
  const kind = params.get("kind") ?? "";
  const consumption = params.get("consumption") ?? "";
  const intention = params.get("intention") ?? "";
  const tag = params.get("tag") ?? "";
  const minRating = MIN_RATINGS.includes(Number(params.get("min-rating")))
    ? Number(params.get("min-rating"))
    : undefined;
  const sort = SORTS.includes(params.get("sort") ?? "") ? (params.get("sort") as string) : "title";
  const limit = LIMITS.includes(Number(params.get("limit"))) ? Number(params.get("limit")) : DEFAULT_LIMIT;
  // The poster grid is the default. Both "grid" and the legacy "cards"
  // spelling select it; only "list" opts into the compact list alternative.
  const view = params.get("view") === "list" ? "list" : "grid";
  const activeFilter =
    query !== "" || kind !== "" || consumption !== "" || intention !== "" || tag !== "" ||
    minRating !== undefined;

  const [text, setText] = useState(query);
  const [tagText, setTagText] = useState(tag);
  const [items, setItems] = useState<WorkCardWire[]>([]);
  const [total, setTotal] = useState<number | null>(null);
  const [nextCursor, setNextCursor] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);
  const [pageLoading, setPageLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [states, setStates] = useState<Record<string, string>>({});
  const [retryTick, setRetryTick] = useState(0);
  const generation = useRef(0);
  // Each pending list request may have read its rows before a selection
  // committed. Only replay picks made during that request, never on later reads.
  const pendingPicks = useRef(new Set<Map<string, ArtworkView>>());
  const knownStates = useRef(new Set<string>());

  // A pause after a space commits the trimmed search to the URL, but the
  // next word still needs the separator in the editable draft.
  useEffect(() => {
    // Back/Forward also cancels an uncommitted draft when only the sort changed.
    setText(value => navigation !== "POP" && value.trim() === query ? value : query);
    setTagText(value => navigation !== "POP" && value.trim() === tag ? value : tag);
  }, [key, navigation, query, tag]);

  // Both fields must update the same URL snapshot, including when pasted
  // or edited inside a single debounce interval.
  useEffect(() => {
    const title = text.trim();
    const name = tagText.trim();
    if (title === query && name === tag) return;
    const timer = setTimeout(() => {
      const next = new URLSearchParams(params);
      setFilter(next, "query", title);
      setFilter(next, "tag", name);
      setParams(next);
    }, SEARCH_DEBOUNCE_MS);
    return () => clearTimeout(timer);
  }, [text, tagText, query, tag, params, setParams]);

  const list = useRef<HTMLUListElement>(null);
  const restore = useRef<ReturnPoint | null>(null);
  useLayoutEffect(() => {
    const point = restore.current;
    if (!point) return;
    restore.current = null;
    const index = items.findIndex(item => item.work_id === point.work);
    const card = list.current?.children[index];
    if (!card) return;
    const links = Array.from(card.querySelectorAll<HTMLAnchorElement>("a"));
    const target = links.find(link => link.getAttribute("href") === point.href)
      ?? card.querySelector<HTMLAnchorElement>(".work-card-link");
    target?.focus({ preventScroll: true });
    const delta = card.getBoundingClientRect().top - point.top;
    if (delta) window.scrollBy(0, delta);
  }, [items]);

  const filters = useMemo(() => ({
    query: query || undefined,
    kind: kind ? [kind] : undefined,
    consumption: consumption ? [consumption] : undefined,
    intention: intention ? [intention] : undefined,
    tags: tag ? [tag] : undefined,
    minRating,
    sort,
    limit,
  }), [query, kind, consumption, intention, tag, minRating, sort, limit]);

  // Load the first page whenever the URL listing request changes. A newer
  // request invalidates every in-flight one, so a stale response is dropped,
  // and the prior list and count stay visible until a response succeeds.
  useEffect(() => {
    const gen = ++generation.current;
    setPageLoading(false);
    setError(null);
    if (total === null) {
      setLoading(true);
    } else {
      setRefreshing(true);
    }
    const picks = new Map<string, ArtworkView>();
    pendingPicks.current.add(picks);
    const point = returnPoints.get(key);
    async function loadRange() {
      let page = await listWorks(filters);
      const rows = [...page.items];
      while (
        gen === generation.current && point && rows.length < point.count &&
        page.items.length > 0 && page.next_cursor
      ) {
        page = await listWorks({ ...filters, cursor: page.next_cursor });
        rows.push(...page.items);
      }
      return { ...page, items: rows };
    }
    loadRange()
      .then((payload) => {
        if (gen !== generation.current) {
          return;
        }
        restore.current = point ?? null;
        if (point) setFiltersOpen(point.filtersOpen);
        returnPoints.delete(key);
        setItems(applyCoverPicks(payload.items, picks));
        setTotal(payload.total);
        setNextCursor(payload.next_cursor);
      })
      .catch((err: unknown) => {
        if (gen === generation.current) {
          setError(errorMessage(err));
          // A failed first page invalidates any cursor from the prior
          // request, so a retry starts a fresh listing.
          setNextCursor(null);
        }
      })
      .finally(() => {
        pendingPicks.current.delete(picks);
        if (gen === generation.current) {
          setLoading(false);
          setRefreshing(false);
        }
      });
    return () => { generation.current++; };
  }, [filters, retryTick]);

  // Resolve the per-edition consumption badges for the visible cards. The
  // list payload carries no per-edition state, so the values come from the
  // edition details; a failed detail never fabricates a state.
  useEffect(() => {
    const gen = generation.current;
    const ids = [...new Set(items.flatMap((c) => c.editions.map((e) => e.id)))];
    const missing = ids.filter((id) => !knownStates.current.has(id));
    if (missing.length === 0) {
      return;
    }
    let cancelled = false;
    void Promise.allSettled(missing.map((id) => editionConsumption(id))).then((results) => {
      if (cancelled || gen !== generation.current) {
        return;
      }
      const patch: Record<string, string> = {};
      results.forEach((result, i) => {
        if (result.status === "fulfilled") {
          patch[missing[i]] = result.value;
          knownStates.current.add(missing[i]);
        }
      });
      if (Object.keys(patch).length > 0) {
        setStates((prev) => ({ ...prev, ...patch }));
      }
    });
    return () => {
      cancelled = true;
    };
  }, [items]);

  function loadMore() {
    if (nextCursor === null) {
      return;
    }
    const gen = generation.current;
    const cursor = nextCursor;
    setPageLoading(true);
    const picks = new Map<string, ArtworkView>();
    pendingPicks.current.add(picks);
    listWorks({ ...filters, cursor })
      .then((payload) => {
        if (gen !== generation.current) {
          return;
        }
        const page = applyCoverPicks(payload.items, picks);
        setItems((prev) => [...prev, ...page]);
        setNextCursor(payload.next_cursor);
      })
      .catch((err: unknown) => {
        if (gen === generation.current) {
          setError(errorMessage(err));
        }
      })
      .finally(() => {
        pendingPicks.current.delete(picks);
        if (gen === generation.current) {
          setPageLoading(false);
        }
      });
  }

  function rememberCard(work: string, card: HTMLLIElement, href: string) {
    if (refreshing || (error && nextCursor === null)) return;
    returnPoints.set(key, { count: items.length, work, href, filtersOpen, top: card.getBoundingClientRect().top });
    if (returnPoints.size > MAX_RETURN_POINTS) {
      const oldest = returnPoints.keys().next();
      if (!oldest.done) returnPoints.delete(oldest.value);
    }
  }

  function withParam(name: string, value: string): URLSearchParams {
    const next = new URLSearchParams(params);
    // A select change can arrive while the debounce is still pending.
    setFilter(next, "query", text.trim());
    setFilter(next, "tag", tagText.trim());
    setFilter(next, name, value);
    return next;
  }

  function setParam(name: string, value: string): void {
    setParams(withParam(name, value));
  }

  function resetFilters(): void {
    const next = new URLSearchParams();
    if (view === "list") {
      next.set("view", "list");
    }
    searchBox.current?.focus();
    setFiltersOpen(false);
    setText("");
    setTagText("");
    setParams(next);
  }

  function retry(): void {
    setError(null);
    if (nextCursor !== null) {
      loadMore();
    } else {
      setRetryTick((t) => t + 1);
    }
  }

  const activeOptions = [
    { name: "kind", value: kind.replaceAll("_", " ") },
    { name: "consumption", value: consumption.replaceAll("_", " ") },
    { name: "intention", value: intention === "none" ? "No intention" : intention.replaceAll("_", " ") },
    { name: "tag", value: tag && "#" + tag },
    { name: "min-rating", value: minRating ? minRating + "/10+" : "" },
    { name: "sort", value: sort === "title" ? "" : "Sort by " + sort.replaceAll("_", " ") },
    { name: "limit", value: limit === DEFAULT_LIMIT ? "" : limit + " per page" },
  ].filter(option => option.value !== "");
  const countLabel = `${total} ${total === 1 ? "work" : "works"}`;

  return (
    <section className="library">
      <div className="library-heading">
        <h2>Library</h2>
        <div className="library-actions">
          <Button
            onClick={() => setParam("view", view === "grid" ? "list" : "")}
          >
            {view === "grid" ? "List view" : "Grid view"}
          </Button>
          <Button variant="primary" onClick={() => navigate("/add")}>Add work</Button>
        </div>
      </div>

      <form className="library-toolbar" role="search" onSubmit={(e) => e.preventDefault()}>
        <label className="library-field library-field-search">
          <span className="visually-hidden">Search</span>
          <Input
            type="search"
            ref={searchBox}
            value={text}
            placeholder="Search by title or alias"
            onChange={(e) => setText(e.target.value)}
          />
        </label>
        <Button ref={filterButton} aria-expanded={filtersOpen} aria-controls="catalog-filters"
          onClick={() => setFiltersOpen(open => !open)}>
          Filters{activeOptions.length > 0 ? " (" + activeOptions.length + ")" : ""}
        </Button>
      </form>

      <div className="library-tabs" role="group" aria-label="Media type">
        <Button
          size="sm"
          variant={kind === "" ? "primary" : "ghost"}
          aria-pressed={kind === ""}
          onClick={() => setParam("kind", "")}
        >
          All
        </Button>
        {QUICK_KINDS.map((k) => (
          <Button
            key={k}
            size="sm"
            variant={kind === k ? "primary" : "ghost"}
            aria-pressed={kind === k}
            onClick={() => setParam("kind", kind === k ? "" : k)}
          >
            {k.replace("_", " ")}
          </Button>
        ))}
      </div>

      <div id="catalog-filters" className="library-filter-panel" hidden={!filtersOpen}>
        <label className="library-field">
          <span>Medium</span>
          <Select value={kind} onChange={(e) => setParam("kind", e.target.value)}>
            <option value="">All</option>
            {KINDS.map((k) => (
              <option key={k} value={k}>
                {k.replace("_", " ")}
              </option>
            ))}
          </Select>
        </label>
        <label className="library-field">
          <span>Status</span>
          <Select value={consumption} onChange={(e) => setParam("consumption", e.target.value)}>
            <option value="">All</option>
            {CONSUMPTIONS.map((c) => (
              <option key={c} value={c}>
                {c === "unknown" ? "Unknown" : c.replace("_", " ")}
              </option>
            ))}
          </Select>
        </label>
        <label className="library-field">
          <span>Intention</span>
          <Select value={intention} onChange={(e) => setParam("intention", e.target.value)}>
            <option value="">All</option>
            {INTENTIONS.map((i) => (
              <option key={i} value={i}>
                {i === "none" ? "No intention" : i.replace("_", " ")}
              </option>
            ))}
          </Select>
        </label>
        <label className="library-field">
          <span>Tag</span>
          <Input
            type="search"
            value={tagText}
            placeholder="manga-translation-candidate"
            onChange={(e) => setTagText(e.target.value)}
          />
        </label>
        <label className="library-field">
          <span>Minimum rating</span>
          <Select
            value={minRating === undefined ? "" : String(minRating)}
            onChange={(e) => setParam("min-rating", e.target.value)}
          >
            <option value="">Any</option>
            {MIN_RATINGS.map((n) => (
              <option key={n} value={n}>
                {n}/10 or more
              </option>
            ))}
          </Select>
        </label>
        <label className="library-field">
          <span>Sort</span>
          <Select value={sort} onChange={(e) => setParam("sort", e.target.value)}>
            {SORTS.map((s) => (
              <option key={s} value={s}>
                {s === "title"
                  ? "Title"
                  : s === "created_at"
                    ? "Created"
                    : s === "updated_at"
                      ? "Updated"
                      : "Rating"}
              </option>
            ))}
          </Select>
        </label>
        <label className="library-field">
          <span>Page size</span>
          <Select value={String(limit)} onChange={(e) => setParam("limit", e.target.value)}>
            {LIMITS.map((n) => (
              <option key={n} value={n}>
                {n}
              </option>
            ))}
          </Select>
        </label>
      </div>

      {(activeOptions.length > 0 || query !== "") && (
        <div className="library-chips" role="group" aria-label="Active filters">
          {activeOptions.map(({ name, value }) => (
            <Button key={name} size="sm" aria-label={"Remove " + value}
              onClick={() => {
                filterButton.current?.focus();
                setParam(name, "");
              }}>
              <span>{value}</span> <span aria-hidden="true">×</span>
            </Button>
          ))}
          <Button size="sm" variant="ghost" onClick={resetFilters}>Reset</Button>
        </div>
      )}

      {total !== null && (
        <p className="library-count" role="status">
          {countLabel}
        </p>
      )}

      {error !== null && (
        <div className="library-error" role="alert">
          <p>{error}</p>
          <Button onClick={retry}>Retry</Button>
        </div>
      )}

      {loading ? (
        <>
          <p className="library-loading">Loading the library…</p>
          <div className="library-skeletons" aria-hidden="true">
            {Array.from({ length: 6 }, (_, index) => (
              <Skeleton className="library-skeleton-card" key={index} />
            ))}
          </div>
        </>
      ) : error !== null && items.length === 0 ? null : items.length === 0 ? (
        <EmptyState
          className="library-empty"
          title={activeFilter ? "No works match the current filters." : "Your library is empty."}
          actionLabel={activeFilter ? "Reset filters" : "Add your first work"}
          onAction={activeFilter ? resetFilters : () => navigate("/add")}
        />
      ) : (
        <>
          {refreshing && (
            <p className="library-refreshing" role="status">
              Updating…
            </p>
          )}
          <ul ref={list} className={view === "grid" ? "library-list library-cards" : "library-list"}>
            {items.map((card) => (
              <li key={card.work_id} onClickCapture={(event) => {
                const href = event.target instanceof Element
                  ? event.target.closest("a[href^='/']")?.getAttribute("href") : null;
                if (href &&
                    !event.ctrlKey && !event.metaKey && !event.shiftKey && !event.altKey) {
                  rememberCard(card.work_id, event.currentTarget, href);
                }
              }}>
                <WorkCardView
                  card={card}
                  states={states}
                  view={view}
                  activeFilter={activeFilter}
                  tagLink={name => "/?" + withParam("tag", name).toString()}
                />
              </li>
            ))}
          </ul>
        </>
      )}

      {nextCursor !== null && (
        <Button
          className="library-more"
          disabled={pageLoading || loading || refreshing}
          onClick={() => void loadMore()}
        >
          {pageLoading ? "Loading more…" : "Load more"}
        </Button>
      )}

      <FindMissingCovers
        onCoverSelected={(artwork) => {
          for (const picks of pendingPicks.current) picks.set(artwork.work_id, artwork);
          setItems((prev) => applyCoverPicks(prev, new Map([[artwork.work_id, artwork]])));
        }}
      />
    </section>
  );
}
