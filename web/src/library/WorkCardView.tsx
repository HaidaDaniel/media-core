// One work in the library: the localized title, original and one row
// per edition with its kind, language and current consumption badge. The
// badges distinguish the states of unrelated editions without combining
// them; missing metadata renders as "Unknown" — nothing is invented. A cover
// is rendered only from the API-supplied local artwork field; without it a
// neutral CSS placeholder is shown.
import type { JSX } from "react";
import { Link } from "react-router-dom";
import { CoverImage } from "../artwork/CoverImage";
import { Badge, Card } from "../ui";
import type { WorkCardWire } from "./libraryApi";
import { displayTitles } from "./titles";

const formatLabels: Record<string, string> = {
  light_novel: "Ранобэ", novel: "Роман", manga: "Манга", anime: "Аниме",
};

const CONSUMPTION_LABELS: Record<string, string> = {
  completed: "Completed",
  in_progress: "In progress",
  paused: "Paused",
  dropped: "Dropped",
  not_started: "Not started",
  unknown: "Unknown",
};

const CONSUMPTION_TONES: Record<string, "neutral" | "success" | "info" | "warning" | "danger"> = {
  completed: "success",
  in_progress: "info",
  paused: "warning",
  dropped: "danger",
};

function consumptionLabel(value: string | undefined): string {
  return CONSUMPTION_LABELS[value ?? "unknown"] ?? "Unknown";
}

function safeSource(url: string): string | null {
  return /^https?:\/\//i.test(url) ? url : null;
}

interface WorkCardViewProps {
  card: WorkCardWire;
  // The per-edition consumption values resolved from the edition details;
  // an absent entry is the explicit unknown state.
  states: Record<string, string>;
  view: "grid" | "list";
  // Marks the server-matched editions when a search or filter is active.
  activeFilter: boolean;
}

export function WorkCardView({ card, states, view, activeFilter }: WorkCardViewProps): JSX.Element {
  const { primary, label, secondary, aliases } = displayTitles(card.titles);
  const workPath = "/works/" + encodeURIComponent(card.work_id);
  const types = new Set([...(card.labels ?? []), ...card.editions.map(e => e.kind)]);
  const formats = Object.keys(formatLabels).filter(key => types.has(key));
  const fallback = types.has("web_novel") ? "Веб-роман" : types.has("book") ? "Книга" : null;
  const matched = new Set(card.matched_edition_ids);
  const showMatch = activeFilter && matched.size > 0;
  const tags = card.tags ?? [];
  const artwork = card.artwork ?? null;
  const source = artwork !== null ? safeSource(artwork.attribution_url) : null;
  return (
    <Card
      className={
        view === "grid" ? "work-card work-card-cards" : "work-card work-card-list"
      }
    >
      <div className="work-card-media">
        <CoverImage src={artwork?.image_url ?? null} label={label} />
        {types.has("watcher") && <Link className="watch-chip" to={workPath + "#watch"}
          aria-label="Release Watcher · журнал проверок" title="Открыть журнал Release Watcher">Watcher</Link>}
        {artwork && !source && <span className="work-card-provider">{artwork.provider}</span>}
        {source !== null && (
          <a
            className="work-card-provider"
            href={source}
            target="_blank"
            rel="noopener noreferrer"
            aria-label="Cover source"
            title={artwork?.provider}
          >
            {view === "grid" && artwork?.provider} ↗
          </a>
        )}
      </div>
      <div className="work-card-body">
        <h3 className="work-card-title">
          <Link className="work-card-link" to={workPath} title={label}>
            <span lang={primary?.language ?? undefined}>{label}</span>
          </Link>
          {primary?.language && <span className="work-card-lang">{primary.language}</span>}
        </h3>
        {secondary && (
          <p className="work-card-aliases" title={aliases.map((t) => t.text).join(" · ")}>
            <span lang={secondary.language ?? undefined}>{secondary.text}</span>
            {aliases.length > 1 && <Link to={workPath + "#titles"} aria-label="Все названия">+{aliases.length - 1}</Link>}
          </p>
        )}
        {(formats.length > 0 || fallback) && <div className="format-labels" aria-label="Форматы произведения">
          {formats.map(key => <span key={key}>{formatLabels[key]}</span>)}
          {!formats.length && <span>{fallback}</span>}
        </div>}
        {tags.length > 0 && (
          <div className="work-card-tags" aria-label="Work tags">
            {tags.slice(0, 2).map((tag) => (
              <Link key={tag} to={`/?tag=${encodeURIComponent(tag)}`} title={tag}>#{tag}</Link>
            ))}
            {tags.length > 2 && <span title={tags.slice(2).join(", ")}>+{tags.length - 2}</span>}
          </div>
        )}
        <ul className="work-editions">
          {card.editions.map((e) => (
            <li
              key={e.id}
              className={
                showMatch && matched.has(e.id) ? "work-edition work-edition-matched" : "work-edition"
              }
            >
              <Link className="work-edition-link" to={`/editions/${encodeURIComponent(e.id)}`}>
                <span className="work-edition-kind">{e.kind}</span>
                <span className="work-edition-lang">{e.language ?? "Unknown"}</span>
              </Link>
              {showMatch && matched.has(e.id) && <span className="work-edition-match">match</span>}
              <Badge
                tone={CONSUMPTION_TONES[states[e.id] ?? "unknown"] ?? "neutral"}
                className={`work-badge work-badge-${states[e.id] ?? "unknown"}`}
              >
                {consumptionLabel(states[e.id])}
              </Badge>
            </li>
          ))}
          {card.editions.length === 0 && <li className="work-edition">No editions yet</li>}
        </ul>
      </div>
    </Card>
  );
}
