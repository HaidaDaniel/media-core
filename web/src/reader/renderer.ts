import type { ComponentType } from "react";

export type ReaderTheme = "dark" | "light";

/** Device-local reading typography presets. Only these values persist. */
export interface ReaderSettings {
  theme: ReaderTheme;
  size: number;
  spacing: number;
  width: number;
}

/**
 * One verified, immutable original or translated chapter section. Reader obtains and pins
 * these fields from the server; renderers only display them and never fetch,
 * write progress or resolve another revision.
 */
export interface VerifiedSection {
  editionId: string;
  provider: string;
  sourceId: string;
  revision: string;
  chapter: number;
  title?: string;
  translationLanguage?: string;
  sourceSha256: string;
  text: string;
}

/**
 * Stable logical location inside one verified section, aligned with the
 * reading anchor shape of task 0164.
 *
 * - `paragraph` is the zero-based newline-delimited paragraph index in the
 *   source text, counting blank lines (split on /\r\n?|\n/).
 * - `offset` is the zero-based Unicode code-point offset within that
 *   paragraph's decoded text, clamped to its length. It is neither a UTF-8
 *   byte offset nor a UTF-16 code-unit offset, so mixed Japanese, Cyrillic
 *   and emoji text keeps the same coordinate across renderers and languages.
 */
export interface ReaderLocation {
  paragraph: number;
  offset: number;
}

export interface RendererProps {
  section: VerifiedSection;
  /** Neighbor chapter numbers in the same pinned revision, data only. */
  previous?: number;
  next?: number;
  settings: ReaderSettings;
  /** Starting logical location when a renderer mounts; optional future resume seam. */
  location?: ReaderLocation;
  /** Called only when the visible logical location changes after initial layout. */
  /** Only a reader-initiated page turn supplies the optional intent. */
  onLocationChange?: (location: ReaderLocation, intent?: "turn") => void;
}

/**
 * Renderer contract: a component renders verified section text and reports
 * visible logical location changes. Reader owns fetching, revision checks,
 * TOC, previous/next navigation, keyboard handling, errors, retry and any
 * progress/position persistence. A renderer must treat text as literal data,
 * emit no executable markup, and release its listeners/objects on unmount.
 */
export interface ReaderRenderer {
  id: string;
  label: string;
  Component: ComponentType<RendererProps>;
}

/** Split source text into logical paragraphs while preserving blank lines. */
export function splitReaderParagraphs(text: string): string[] {
  return text.split(/\r\n?|\n/);
}

/** Length of one paragraph in Unicode code points, the 0164 offset unit. */
export function readerParagraphLength(paragraph: string): number {
  return Array.from(paragraph).length;
}

/** Clamp a logical location without changing its paragraph or offset units. */
export function normalizeReaderLocation(text: string, location: ReaderLocation): ReaderLocation {
  const paragraphs = splitReaderParagraphs(text);
  const rawParagraph = Number.isFinite(location.paragraph) ? Math.trunc(location.paragraph) : 0;
  const paragraph = Math.min(Math.max(0, rawParagraph), paragraphs.length - 1);
  const length = readerParagraphLength(paragraphs[paragraph]);
  const rawOffset = Number.isFinite(location.offset) ? Math.trunc(location.offset) : 0;
  const offset = Math.min(Math.max(0, rawOffset), length);
  return { paragraph, offset };
}

export function readerLocationsEqual(a: ReaderLocation | undefined, b: ReaderLocation | undefined): boolean {
  return a !== undefined && b !== undefined && a.paragraph === b.paragraph && a.offset === b.offset;
}
