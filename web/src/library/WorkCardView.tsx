// One work in the library: the preferred title, the alias line and one row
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

const CONSUMPTION_LABELS: Record<string, string> = {
  completed: "Completed",
  in_progress: "In progress",
  paused: "Paused",
  dropped: "Dropped",
  not_started: "Not started",
  unknown: "Unknown",
};

const INTENTION_LABELS: Record<string, string> = {
  interested: "Interested",
  saved: "Saved",
  planned: "Planned",
  not_interested: "Not interested",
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
  view: "grid" | "list";
  // Marks the server-matched editions when a search or filter is active.
  activeFilter: boolean;
  tagLink: (tag: string) => string;
}

export function WorkCardView({ card, view, activeFilter, tagLink }: WorkCardViewProps): JSX.Element {
  const preferred = card.titles.find((t) => t.preferred) ?? card.titles[0];
  const aliases = card.titles.filter((t) => t.id !== preferred?.id);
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
      <div className="work-card-media" data-initial={Array.from(preferred?.text.trim() ?? "")[0]}>
        <CoverImage src={artwork?.image_url ?? null} label={preferred?.text} />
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
          <Link className="work-card-link" to={`/works/${encodeURIComponent(card.work_id)}`} title={preferred?.text}>
            <span>{preferred ? preferred.text : "Unknown"}</span>
          </Link>
          {preferred?.language ? <span className="work-card-lang">{preferred.language}</span> : null}
        </h3>
        {aliases.length > 0 && (
          <p className="work-card-aliases" title={aliases.map((t) => t.text).join(" · ")}>
            {aliases.map((t) => (
              <span key={t.id} className="work-card-alias">
                {t.text}
                {t.language ? ` (${t.language})` : ""}
              </span>
            ))}
          </p>
        )}
        {tags.length > 0 && (
          <div className="work-card-tags" aria-label="Work tags">
            {tags.slice(0, 2).map((tag) => (
              <Link key={tag} to={tagLink(tag)} title={tag}>#{tag}</Link>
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
                tone={CONSUMPTION_TONES[e.current_consumption ?? "unknown"] ?? "neutral"}
                className={`work-badge work-badge-${e.current_consumption ?? "unknown"}`}
              >
                {consumptionLabel(e.current_consumption)}
              </Badge>
              {e.current_intention && Object.hasOwn(INTENTION_LABELS, e.current_intention) && (
                <Badge tone="info">{INTENTION_LABELS[e.current_intention]}</Badge>
              )}
            </li>
          ))}
          {card.editions.length === 0 && <li className="work-edition">No editions yet</li>}
        </ul>
      </div>
    </Card>
  );
}
