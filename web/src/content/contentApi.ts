// Browser-session wire client for the content library. It never accepts a
// bearer key: every request uses the same-origin cookie session and the
// in-memory CSRF token held by api/client.ts. The machine Library API stays
// bearer-only and is not touched here.
import { get, post } from "../api/client";

export interface LibraryStatusWire {
  configured: boolean;
  library_root_configured: boolean;
}

export interface SourceWire {
  id: string;
  provider: string;
  external_id: string;
  edition_id: string;
  language: string;
  title: string;
  current_revision: string | null;
}

export interface RevisionWire {
  id: string;
  inventory_sha256: string;
  chapter_count: number;
  published_at: string;
}

export interface SourceViewWire {
  source: SourceWire;
  current_inventory: { chapters: Array<{ number: number; filename: string; source_sha256: string }> } | null;
  revisions: RevisionWire[];
}

export interface TranslationVersionWire {
  id: string;
  edition_id: string;
  language: string;
  source_revision: string;
  translator_run_id?: string;
  origin: string;
  status: string;
}

export interface TranslationProgressWire {
  total: number;
  approved: number;
  translated: number;
}

export interface DownloadJobWire {
  id: string;
  provider: string;
  source_id: string;
  status: string;
  missing_chapters: number[];
  refresh_chapters: number[];
  remove_chapters: number[];
  attempts: number;
  last_error: string | null;
}

export interface ImportResultWire {
  name: string;
  status: string;
  chapters: number;
  revision_id: string | null;
  quarantine: string | null;
  reason: string | null;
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
  format: string;
  chapters: number;
  title?: string;
  creator?: string;
  language?: string;
  duplicates?: DuplicateCandidateWire[];
  warnings?: string[];
}

export function previewInboxImport(name: string): Promise<InboxPreviewWire> {
  return post<InboxPreviewWire>("/library-browser/import-preview", { name });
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

export function setPolicy(input: PolicyInput): Promise<{ provider: string; source_id: string; mode: string; enabled: boolean }> {
  return post("/library-browser/acquisition/policies", input);
}

export interface CreateTranslationInput {
  edition_id: string;
  language: string;
  source_id: string;
  source_revision: string;
  translator_run_id: string;
}

export function createTranslation(input: CreateTranslationInput): Promise<TranslationVersionWire> {
  return post<TranslationVersionWire>("/library-browser/translations", input);
}
