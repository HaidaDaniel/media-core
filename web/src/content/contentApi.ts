// Browser-session wire client for the content library. It never accepts a
// bearer key: every request uses the same-origin cookie session and the
// in-memory CSRF token held by api/client.ts. The machine Library API stays
// bearer-only and is not touched here.
//
// The wire shapes below mirror the Go serialization of the application
// views one-for-one (task 0100 audit): library.Source carries source_id
// (the internal content_sources row id) plus a nested source identity
// {provider, id}; absent optional Go fields arrive as undefined, never as
// null.
import { get, post } from "../api/client";

export interface LibraryStatusWire {
  configured: boolean;
  library_root_configured: boolean;
  watcher_configured?: boolean;
  watcher_sync_configured?: boolean;
  narou_downloader_configured?: boolean;
}

export interface SourceWire {
  // source_id is the internal content_sources row id; it addresses the
  // source in translation-draft requests.
  source_id: string;
  // source is the canonical external identity used by acquisition, policy,
  // import and external-translation routes.
  source: { provider: string; id: string };
  edition_id: string;
  language: string;
  title: string;
  source_url?: string;
  // current_revision is omitted until a revision is published.
  current_revision?: string;
  created_at: string;
  updated_at: string;
}

export interface RevisionWire {
  revision_id: string;
  inventory_sha256: string;
  chapter_count: number;
  published_at: string;
}

export interface InventoryChapterWire {
  number: number;
  filename: string;
  source_sha256: string;
  title?: string;
}

export interface InventoryWire {
  version: number;
  source: { provider: string; id: string };
  language: string;
  title: string;
  chapters: InventoryChapterWire[];
  inventory_sha256: string;
}

export interface SourceViewWire {
  source: SourceWire;
  current_inventory?: InventoryWire | null;
  revisions: RevisionWire[];
}

export interface TranslationVersionWire {
  id: string;
  edition_id: string;
  language: string;
  source_id: string;
  source_revision: string;
  translator_run_id?: string;
  origin: string;
  status: string;
  created_at: string;
  updated_at: string;
  finalized_at?: string;
}

// TranslationProgressWire mirrors library.TranslationProgress; its counters
// are translation-side only and never carry published, downloaded or read
// chapter counts.
export interface TranslationProgressWire {
  total: number;
  translated: number;
  missing: number;
  stale: number;
  approved: number;
}

export interface DownloadJobWire {
  id: string;
  provider: string;
  source_id: string;
  missing_chapters: number[];
  refresh_chapters: number[];
  remove_chapters: number[];
  status: string;
  attempts: number;
  max_attempts: number;
  error?: string;
  last_error?: string;
  published_revision?: string;
  created_at: string;
  updated_at: string;
  completed_at?: string;
}

export interface ImportResultWire {
  name: string;
  status: string;
  chapters: number;
  // revision_id, quarantine and reason are omitted (undefined) unless the
  // import published or quarantined.
  revision_id?: string;
  quarantine?: string;
  reason?: string;
}

export function libraryStatus(): Promise<LibraryStatusWire> {
  return get<LibraryStatusWire>("/library-browser/status");
}

export function librarySource(provider: string, sourceID: string): Promise<SourceViewWire> {
  return get<SourceViewWire>(`/library-browser/sources/${encodeURIComponent(provider)}/${encodeURIComponent(sourceID)}`);
}

export function libraryTranslations(editionID: string): Promise<TranslationVersionWire[]> {
  return get<TranslationVersionWire[]>(`/library-browser/editions/${encodeURIComponent(editionID)}/translations`);
}

export function libraryProgress(editionID: string): Promise<TranslationProgressWire> {
  return get<TranslationProgressWire>(`/library-browser/editions/${encodeURIComponent(editionID)}/translation-progress`);
}

export function libraryJob(jobID: string): Promise<DownloadJobWire> {
  return get<DownloadJobWire>(`/library-browser/download-jobs/${encodeURIComponent(jobID)}`);
}

export interface BindSourceInput {
  provider: string;
  source_id: string;
  edition_id: string;
  language: string;
  title: string;
}

export function bindLibrarySource(input: BindSourceInput): Promise<SourceWire> {
  return post<SourceWire>("/library-browser/sources", input);
}

export interface ImportInput {
  name: string;
  edition_id: string;
  preview_id: string;
  base_revision: string;
  provider: string;
  source_id: string;
  language: string;
  title: string;
  dry_run: boolean;
  override_duplicates: boolean;
}

export function importInbox(input: ImportInput): Promise<ImportResultWire> {
  return post<ImportResultWire>("/library-browser/import", input);
}

export interface DuplicateCandidateWire {
  where: string;
  work_id?: string;
  name?: string;
  title: string;
}

export interface InboxPreviewWire {
  name: string;
  // Name-only inspections are read-only and have no target fields.
  provider?: string;
  source_id?: string;
  edition_id?: string;
  preview_id?: string;
  base_revision?: string;
  format: string;
  chapters: number;
  title?: string;
  creator?: string;
  language?: string;
  duplicates?: DuplicateCandidateWire[];
  warnings?: string[];
}

export function previewInboxImport(name: string, target?: { provider: string; source_id: string }): Promise<InboxPreviewWire> {
  return post<InboxPreviewWire>("/library-browser/import-preview", { name, ...target });
}

export interface ExternalTranslationInput {
  edition_id: string;
  provider: string;
  source_id: string;
  source_revision: string;
  language: string;
  chapters: Array<{ number: number; text: string }>;
}

export function importExternalTranslation(input: ExternalTranslationInput): Promise<TranslationVersionWire> {
  return post<TranslationVersionWire>("/library-browser/translations/import", input);
}

export interface CreateJobInput {
  provider: string;
  source_id: string;
  missing_chapters: number[];
  refresh_chapters: number[];
  remove_chapters: number[];
  trigger: string;
  max_attempts: number;
}

export function createDownloadJob(input: CreateJobInput): Promise<DownloadJobWire> {
  return post<DownloadJobWire>("/library-browser/download-jobs", input);
}

export interface PolicyInput {
  provider: string;
  source_id: string;
  mode: string;
  enabled: boolean;
}

export function setPolicy(input: PolicyInput, signal?: AbortSignal): Promise<{ provider: string; source_id: string; mode: string; enabled: boolean }> {
  return post("/library-browser/acquisition/policies", input, signal);
}

export interface CreateTranslationInput {
  edition_id: string;
  language: string;
  // source_id addresses the internal content_sources row id (SourceWire
  // .source_id); the server resolves drafts by that id and falls back to
  // the edition's first source only when it is omitted.
  source_id: string;
  source_revision: string;
  translator_run_id: string;
}

export function createTranslation(input: CreateTranslationInput): Promise<TranslationVersionWire> {
  return post<TranslationVersionWire>("/library-browser/translations", input);
}

export interface ProgressRecordWire {
  id: string;
  unit: string;
  position: string;
  // total is null when no total was recorded; never zero or an estimate.
  total: string | null;
  label?: string | null;
}

// EditionContentWire mirrors app.LibraryEditionContent: the edition view
// (with personal reading progress), its bound sources with published
// revisions and current inventories, the real translation_versions rows and
// the aggregate translation progress. The four chapter counters stay in
// distinct containers: revisions[].chapter_count (published),
// current_inventory.chapters (downloaded), translation_progress (translated)
// and edition.progress (read).
export interface EditionContentWire {
  edition: {
    id: string;
    work_id: string;
    kind: string;
    language?: string | null;
    titles: Array<{ id: string; text: string; language?: string | null; kind: string; preferred: boolean }>;
    progress: {
      chapter?: ProgressRecordWire | null;
      volume?: ProgressRecordWire | null;
      episode?: ProgressRecordWire | null;
      page?: ProgressRecordWire | null;
      percent?: ProgressRecordWire | null;
    };
  };
  sources: SourceViewWire[];
  translations: TranslationVersionWire[];
  translation_progress: TranslationProgressWire;
}

export function libraryEdition(editionID: string): Promise<EditionContentWire> {
  return get<EditionContentWire>(`/library-browser/editions/${encodeURIComponent(editionID)}`);
}

export interface InboxChoice {
  handle: string;
  label: string;
  format: string;
}

export function listInbox() {
  return get<{ entries: InboxChoice[]; truncated: boolean }>("/library-browser/inbox");
}

export function previewPickedEntry(handle: string, target?: { provider: string; source_id: string }) {
  return post<InboxPreviewWire>("/library-browser/import-preview", { entry_handle: handle, ...target });
}

export function importPickedEntry(handle: string, input: ImportInput) {
  const { name: _name, ...confirmed } = input;
  return post<ImportResultWire>("/library-browser/import", { entry_handle: handle, ...confirmed });
}
