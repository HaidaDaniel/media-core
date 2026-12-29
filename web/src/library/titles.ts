import type { TitleWire } from "./libraryApi";

const originalScript = /[\p{Script=Han}\p{Script=Katakana}\p{Script=Hiragana}]/u;

function rank(t: TitleWire) {
  const lang = t.language?.toLowerCase() ?? "";
  if ((!lang || /^ja(-|$)/.test(lang)) && originalScript.test(t.text) && !/\p{Script=Cyrillic}/u.test(t.text)) return 5;
  if (/^ru(-|$)/.test(lang) || (!lang && /\p{Script=Cyrillic}/u.test(t.text))) return 0;
  if (/^en(-|$)/.test(lang)) return 1;
  if (lang === "ja-latn" || t.kind === "romanized") return 2;
  if (!lang && /\p{Script=Latin}/u.test(t.text)) return 3;
  return 4;
}

// Display choices never change the preferred title, lookup inputs or search.
export function displayTitles(titles: TitleWire[]) {
  const ordered = [...titles].sort((a, b) =>
    rank(a) - rank(b) || Number(b.preferred) - Number(a.preferred));
  const primary = ordered.find(t => rank(t) < 5);
  const aliases = ordered.filter(t => t !== primary);
  const original = aliases.find(t => rank(t) === 5);
  const secondary = original ?? aliases[0];
  const label = primary?.text ?? (titles.length ? "Название без перевода" : "Unknown");
  return { primary, label, aliases, secondary };
}
