package mcp

import (
	"context"
	"encoding/base64"
	"encoding/json"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/library"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Library inventory and job read tool names.
const (
	ToolGetLibraryStatus              = "get_library_status"
	ToolGetLibraryWork                = "get_library_work"
	ToolGetLibraryEdition             = "get_library_edition"
	ToolGetLibrarySource              = "get_library_source"
	ToolListLibraryTranslations       = "list_library_translations"
	ToolGetLibraryTranslationProgress = "get_library_translation_progress"
	ToolGetLibraryJob                 = "get_library_job"
)

// inventoryChapterPageSize bounds one page of downloaded chapter metadata.
// The full inventory remains available through the explicit next_cursor
// returned by the source and embedded summaries.
const inventoryChapterPageSize = 50

// RuntimeConfig carries local process configuration the MCP server reports
// read-only in get_library_status. These are deployment flags, never remote
// health checks or browser inputs.
type RuntimeConfig struct {
	WatcherConfigured         bool
	WatcherSyncConfigured     bool
	NarouDownloaderConfigured bool
}

// libraryStatus is the browser status summary exposed through MCP. It
// reports local configuration only and never probes the library volume or
// the remote Watcher.
type libraryStatus struct {
	Configured                bool `json:"configured"`
	LibraryRootConfigured     bool `json:"library_root_configured"`
	WatcherConfigured         bool `json:"watcher_configured"`
	WatcherSyncConfigured     bool `json:"watcher_sync_configured"`
	NarouDownloaderConfigured bool `json:"narou_downloader_configured"`
}

// libraryInventoryPage is one bounded page of a source's current downloaded
// inventory. Chapter text never appears here; the item metadata mirrors the
// browser source summary.
type libraryInventoryPage struct {
	Version         int                    `json:"version"`
	Source          library.SourceIdentity `json:"source"`
	Language        string                 `json:"language"`
	Title           string                 `json:"title"`
	Chapters        []library.Chapter      `json:"chapters"`
	InventorySHA256 string                 `json:"inventory_sha256"`
	ChapterCount    int                    `json:"chapter_count"`
	NextCursor      string                 `json:"next_cursor,omitempty"`
}

// librarySourceContentView is the browser source summary with a paginated
// current inventory.
type librarySourceContentView struct {
	Source           library.Source            `json:"source"`
	CurrentInventory *libraryInventoryPage     `json:"current_inventory,omitempty"`
	Revisions        []library.RevisionSummary `json:"revisions"`
}

// libraryTranslationsContentView lists translation version metadata for
// one edition. It is an object so both success and failure use the same
// structured tool-output shape without chapter text.
type libraryTranslationsContentView struct {
	Versions []library.TranslationVersion `json:"versions"`
}

// libraryEditionContentView is the browser edition summary with paged
// source inventories. Personal reading progress stays in edition.progress,
// separate from translation_progress.
type libraryEditionContentView struct {
	Edition             app.EditionView              `json:"edition"`
	Sources             []librarySourceContentView   `json:"sources"`
	Translations        []library.TranslationVersion `json:"translations"`
	TranslationProgress library.TranslationProgress  `json:"translation_progress"`
}

// libraryWorkContentView is the browser work summary with per-edition
// content summaries.
type libraryWorkContentView struct {
	Work     app.WorkView                `json:"work"`
	Editions []libraryEditionContentView `json:"editions"`
}

var getLibraryStatusSchema = map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"properties":           map[string]any{},
}

var getLibraryWorkSchema = map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"required":             []any{"work_id"},
	"properties": map[string]any{
		"work_id": map[string]any{"type": "string", "minLength": 1},
	},
}

var getLibraryEditionSchema = map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"required":             []any{"edition_id"},
	"properties": map[string]any{
		"edition_id": map[string]any{"type": "string", "minLength": 1},
	},
}

var getLibrarySourceSchema = map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"required":             []any{"provider", "source_id"},
	"properties": map[string]any{
		"provider": map[string]any{"type": "string", "minLength": 1},
		"source_id": map[string]any{
			"type":        "string",
			"minLength":   1,
			"description": "The external source ID (not the internal content source UUID).",
		},
		"edition_id": map[string]any{
			"type":        []any{"null", "string"},
			"description": "Optional edition context; a source bound to another edition is rejected as not_found.",
		},
		"cursor": map[string]any{
			"type":        []any{"null", "string"},
			"maxLength":   2048,
			"description": "Opaque chapter continuation cursor from a previous source, edition or work response; bound to this source and its current revision.",
		},
	},
}

var listLibraryTranslationsSchema = map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"required":             []any{"edition_id"},
	"properties": map[string]any{
		"edition_id": map[string]any{"type": "string", "minLength": 1},
		"version_id": map[string]any{
			"type":        []any{"null", "string"},
			"description": "Optional translation version ID to verify within this edition; a version belonging to another edition is rejected as not_found.",
		},
	},
}

var getLibraryTranslationProgressSchema = map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"required":             []any{"edition_id"},
	"properties": map[string]any{
		"edition_id": map[string]any{"type": "string", "minLength": 1},
	},
}

var getLibraryJobSchema = map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"required":             []any{"job_id"},
	"properties": map[string]any{
		"job_id": map[string]any{"type": "string", "minLength": 1},
	},
}

type getLibraryWorkInput struct {
	WorkID string `json:"work_id"`
}

type getLibraryEditionInput struct {
	EditionID string `json:"edition_id"`
}

type getLibrarySourceInput struct {
	Provider  string  `json:"provider"`
	SourceID  string  `json:"source_id"`
	EditionID *string `json:"edition_id"`
	Cursor    *string `json:"cursor"`
}

type listLibraryTranslationsInput struct {
	EditionID string  `json:"edition_id"`
	VersionID *string `json:"version_id"`
}

type getLibraryTranslationProgressInput struct {
	EditionID string `json:"edition_id"`
}

type getLibraryJobInput struct {
	JobID string `json:"job_id"`
}

type chapterCursor struct {
	Version   int    `json:"v"`
	Provider  string `json:"provider"`
	SourceID  string `json:"source_id"`
	EditionID string `json:"edition_id"`
	Revision  string `json:"revision"`
	Offset    int    `json:"offset"`
}

func init() {
	trackTools(
		ToolGetLibraryStatus,
		ToolGetLibraryWork,
		ToolGetLibraryEdition,
		ToolGetLibrarySource,
		ToolListLibraryTranslations,
		ToolGetLibraryTranslationProgress,
		ToolGetLibraryJob,
	)
}

// RegisterInventoryTools installs the read-only content-library inventory
// and job status tools. They delegate to the shared browser summary
// services; no tool creates, runs or schedules a job or reads chapter text.
func RegisterInventoryTools(s *Server) {
	AddTool(s, &mcpsdk.Tool{
		Name:        ToolGetLibraryStatus,
		Description: "Read local content-library configuration flags. Reports whether a library root, Watcher endpoint/token configuration, Watcher event sync and the Narou downloader are configured. These are local settings only, not a remote Watcher health check; a configured library that is temporarily unreadable still reports configured=true here while inventory reads fail with storage_error.",
		InputSchema: getLibraryStatusSchema,
		Annotations: readOnlyAnnotations(),
	}, s.handleGetLibraryStatus)
	AddTool(s, &mcpsdk.Tool{
		Name:        ToolGetLibraryWork,
		Description: "Read the browser content summary for one work: the catalog work view plus each edition's personal state, bound sources, revisions, current downloaded inventory (paged with next_cursor), translation versions (draft/approved/published metadata, never chapter text) and aggregate translation progress. Personal reading progress stays inside each edition's edition.progress field. Continue a paged source with get_library_source and the returned next_cursor.",
		InputSchema: getLibraryWorkSchema,
		Annotations: readOnlyAnnotations(),
	}, s.handleGetLibraryWork)
	AddTool(s, &mcpsdk.Tool{
		Name:        ToolGetLibraryEdition,
		Description: "Read the browser content summary for one edition: personal state, bound sources with local source language and revisions, current downloaded inventory (paged with next_cursor), translation versions (draft/approved/published metadata, never chapter text) and aggregate translation progress. Published revision counts, downloaded inventory counts, translation progress counts and personal reading progress are separate fields. Continue a paged source with get_library_source and the returned next_cursor.",
		InputSchema: getLibraryEditionSchema,
		Annotations: readOnlyAnnotations(),
	}, s.handleGetLibraryEdition)
	AddTool(s, &mcpsdk.Tool{
		Name:        ToolGetLibrarySource,
		Description: "Read one bound content source by external provider and source ID: identity, bound edition, local source language, revision summaries and current downloaded inventory metadata (no chapter text). The inventory is returned in bounded pages of 50 chapters; pass next_cursor with the same provider/source_id to continue the same revision. An optional edition_id pins the edition and rejects a source bound to another edition. The cursor is opaque, bound to the source and current revision, and rejected after a revision change or for another source.",
		InputSchema: getLibrarySourceSchema,
		Annotations: readOnlyAnnotations(),
	}, s.handleGetLibrarySource)
	AddTool(s, &mcpsdk.Tool{
		Name:        ToolListLibraryTranslations,
		Description: "List translation version metadata for one edition: language, bound source and revision, origin, status (draft, approved or published), timestamps and exact identifiers. No draft text or chapter bodies are returned. An optional version_id filters to that version and rejects a version belonging to another edition as not_found.",
		InputSchema: listLibraryTranslationsSchema,
		Annotations: readOnlyAnnotations(),
	}, s.handleListLibraryTranslations)
	AddTool(s, &mcpsdk.Tool{
		Name:        ToolGetLibraryTranslationProgress,
		Description: "Read aggregate translation progress for one edition: total, translated, missing, stale and approved chapter counters computed from the latest version per language. These translation-side counters are distinct from published revision counts and from personal reading progress.",
		InputSchema: getLibraryTranslationProgressSchema,
		Annotations: readOnlyAnnotations(),
	}, s.handleGetLibraryTranslationProgress)
	AddTool(s, &mcpsdk.Tool{
		Name:        ToolGetLibraryJob,
		Description: "Read one download job by job ID, including status, requested chapter numbers, attempts, result metadata and timestamps. This is a side-effect-free status read used for polling; it never creates, schedules, claims or runs a job. Unknown job IDs return not_found; chapter text and machine paths are never returned.",
		InputSchema: getLibraryJobSchema,
		Annotations: readOnlyAnnotations(),
	}, s.handleGetLibraryJob)
}

func (s *Server) handleGetLibraryStatus(_ context.Context, _ *mcpsdk.CallToolRequest, _ struct{}) (*mcpsdk.CallToolResult, libraryStatus, error) {
	configured := s.Service().LibraryEnabled()
	return nil, libraryStatus{
		Configured:                configured,
		LibraryRootConfigured:     configured,
		WatcherConfigured:         s.runtime.WatcherConfigured,
		WatcherSyncConfigured:     s.runtime.WatcherSyncConfigured,
		NarouDownloaderConfigured: s.runtime.NarouDownloaderConfigured,
	}, nil
}

func (s *Server) handleGetLibraryWork(ctx context.Context, _ *mcpsdk.CallToolRequest, in getLibraryWorkInput) (*mcpsdk.CallToolResult, libraryWorkContentView, error) {
	view, err := s.Service().LibraryWork(ctx, in.WorkID)
	if err != nil {
		return Failure(err), libraryWorkContentView{}, nil
	}
	out, err := projectWorkContent(view)
	if err != nil {
		return Failure(err), libraryWorkContentView{}, nil
	}
	return nil, out, nil
}

func (s *Server) handleGetLibraryEdition(ctx context.Context, _ *mcpsdk.CallToolRequest, in getLibraryEditionInput) (*mcpsdk.CallToolResult, libraryEditionContentView, error) {
	view, err := s.Service().LibraryEdition(ctx, in.EditionID)
	if err != nil {
		return Failure(err), libraryEditionContentView{}, nil
	}
	out, err := projectEditionContent(view)
	if err != nil {
		return Failure(err), libraryEditionContentView{}, nil
	}
	return nil, out, nil
}

func (s *Server) handleGetLibrarySource(ctx context.Context, _ *mcpsdk.CallToolRequest, in getLibrarySourceInput) (*mcpsdk.CallToolResult, librarySourceContentView, error) {
	var cursor *chapterCursor
	if in.Cursor != nil && *in.Cursor != "" {
		decoded, err := decodeChapterCursor(*in.Cursor)
		if err != nil {
			return Failure(err), librarySourceContentView{}, nil
		}
		cursor = &decoded
	}
	view, err := s.Service().LibrarySource(ctx, in.Provider, in.SourceID)
	if err != nil {
		return Failure(err), librarySourceContentView{}, nil
	}
	if in.EditionID != nil && *in.EditionID != "" && view.Source.EditionID != *in.EditionID {
		return Failure(app.NewAppError(app.ErrNotFound, "the requested source was not found in this edition")), librarySourceContentView{}, nil
	}
	offset := 0
	if cursor != nil {
		if err := validateChapterCursor(*cursor, view.Source); err != nil {
			return Failure(err), librarySourceContentView{}, nil
		}
		offset = cursor.Offset
	}
	out, err := pageSourceContent(view, offset)
	if err != nil {
		return Failure(err), librarySourceContentView{}, nil
	}
	return nil, out, nil
}

func (s *Server) handleListLibraryTranslations(ctx context.Context, _ *mcpsdk.CallToolRequest, in listLibraryTranslationsInput) (*mcpsdk.CallToolResult, libraryTranslationsContentView, error) {
	versions, err := s.Service().LibraryTranslations(ctx, in.EditionID)
	if err != nil {
		return Failure(err), libraryTranslationsContentView{}, nil
	}
	if versions == nil {
		versions = []library.TranslationVersion{}
	}
	if in.VersionID != nil && *in.VersionID != "" {
		found := []library.TranslationVersion{}
		for _, v := range versions {
			if v.ID == *in.VersionID {
				found = append(found, v)
				break
			}
		}
		if len(found) == 0 {
			return Failure(app.NewAppError(app.ErrNotFound, "the requested translation version was not found in this edition")), libraryTranslationsContentView{}, nil
		}
		versions = found
	}
	return nil, libraryTranslationsContentView{Versions: versions}, nil
}

func (s *Server) handleGetLibraryTranslationProgress(ctx context.Context, _ *mcpsdk.CallToolRequest, in getLibraryTranslationProgressInput) (*mcpsdk.CallToolResult, library.TranslationProgress, error) {
	progress, err := s.Service().LibraryTranslationProgress(ctx, in.EditionID)
	if err != nil {
		return Failure(err), library.TranslationProgress{}, nil
	}
	return nil, progress, nil
}

// Project job state explicitly. Downloader error messages, operator names,
// run diagnostics and internal refresh handles can contain local data.
type jobStatusView struct {
	ID                string         `json:"id"`
	Provider          string         `json:"provider"`
	SourceID          string         `json:"source_id"`
	MissingChapters   []int          `json:"missing_chapters"`
	RefreshChapters   []int          `json:"refresh_chapters"`
	RemoveChapters    []int          `json:"remove_chapters"`
	Status            string         `json:"status"`
	Trigger           string         `json:"trigger"`
	Attempts          int            `json:"attempts"`
	MaxAttempts       int            `json:"max_attempts"`
	LeaseUntil        string         `json:"lease_until,omitempty"`
	PublishedRevision string         `json:"published_revision,omitempty"`
	Result            *jobResultView `json:"result,omitempty"`
	CreatedAt         string         `json:"created_at"`
	UpdatedAt         string         `json:"updated_at"`
	CompletedAt       string         `json:"completed_at,omitempty"`
}

type jobResultView struct {
	Status   string                       `json:"status"`
	Chapters []library.DownloadJobChapter `json:"chapters"`
}

func (s *Server) handleGetLibraryJob(ctx context.Context, _ *mcpsdk.CallToolRequest, in getLibraryJobInput) (*mcpsdk.CallToolResult, jobStatusView, error) {
	job, err := s.Service().LibraryDownloadJob(ctx, in.JobID)
	if err != nil {
		return Failure(err), jobStatusView{}, nil
	}
	return nil, projectJob(job), nil
}

func projectJob(job library.DownloadJob) jobStatusView {
	view := jobStatusView{
		ID: job.ID, Provider: job.Provider, SourceID: job.SourceID, Status: job.Status,
		Trigger: job.Trigger, Attempts: job.Attempts, MaxAttempts: job.MaxAttempts,
		MissingChapters: job.MissingChapters, RefreshChapters: job.RefreshChapters, RemoveChapters: job.RemoveChapters,
		LeaseUntil: job.LeaseUntil, PublishedRevision: job.PublishedRevision,
		CreatedAt: job.CreatedAt, UpdatedAt: job.UpdatedAt, CompletedAt: job.CompletedAt,
	}
	if job.Result != nil {
		view.Result = &jobResultView{Status: job.Result.Status, Chapters: job.Result.Chapters}
	}
	return view
}

func projectWorkContent(view app.LibraryWorkContent) (libraryWorkContentView, error) {
	out := libraryWorkContentView{
		Work:     view.Work,
		Editions: make([]libraryEditionContentView, 0, len(view.Editions)),
	}
	for _, edition := range view.Editions {
		projected, err := projectEditionContent(edition)
		if err != nil {
			return libraryWorkContentView{}, err
		}
		out.Editions = append(out.Editions, projected)
	}
	return out, nil
}

func projectEditionContent(view app.LibraryEditionContent) (libraryEditionContentView, error) {
	translations := view.Translations
	if translations == nil {
		translations = []library.TranslationVersion{}
	}
	out := libraryEditionContentView{
		Edition:             view.Edition,
		Sources:             make([]librarySourceContentView, 0, len(view.Sources)),
		Translations:        translations,
		TranslationProgress: view.TranslationProgress,
	}
	for _, source := range view.Sources {
		projected, err := pageSourceContent(source, 0)
		if err != nil {
			return libraryEditionContentView{}, err
		}
		out.Sources = append(out.Sources, projected)
	}
	return out, nil
}

func pageSourceContent(view app.LibrarySourceView, offset int) (librarySourceContentView, error) {
	revisions := view.Revisions
	if revisions == nil {
		revisions = []library.RevisionSummary{}
	}
	out := librarySourceContentView{
		Source:    view.Source,
		Revisions: revisions,
	}
	if view.CurrentInventory == nil {
		if offset != 0 {
			return librarySourceContentView{}, invalidChapterCursor("the chapter cursor does not match the current source revision; reload the source")
		}
		return out, nil
	}
	chapters := view.CurrentInventory.Chapters
	if offset < 0 || offset > len(chapters) || (len(chapters) == 0 && offset != 0) {
		return librarySourceContentView{}, invalidChapterCursor("the chapter cursor is past the end of the current inventory")
	}
	if offset == len(chapters) && len(chapters) > 0 {
		return librarySourceContentView{}, invalidChapterCursor("the chapter cursor is past the end of the current inventory")
	}
	end := min(offset+inventoryChapterPageSize, len(chapters))
	pageChapters := append([]library.Chapter{}, chapters[offset:end]...)
	page := &libraryInventoryPage{
		Version:         view.CurrentInventory.Version,
		Source:          view.CurrentInventory.Source,
		Language:        view.CurrentInventory.Language,
		Title:           view.CurrentInventory.Title,
		Chapters:        pageChapters,
		InventorySHA256: view.CurrentInventory.InventorySHA256,
		ChapterCount:    len(chapters),
	}
	if end < len(chapters) {
		page.NextCursor = encodeChapterCursor(view.Source, end)
	}
	out.CurrentInventory = page
	return out, nil
}

func encodeChapterCursor(source library.Source, offset int) string {
	raw, err := json.Marshal(chapterCursor{
		Version:   1,
		Provider:  source.Identity.Provider,
		SourceID:  source.Identity.ID,
		EditionID: source.EditionID,
		Revision:  source.CurrentRevision,
		Offset:    offset,
	})
	if err != nil {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString(raw)
}

func decodeChapterCursor(raw string) (chapterCursor, error) {
	if raw == "" || len(raw) > 2048 {
		return chapterCursor{}, invalidChapterCursor("the chapter cursor is invalid")
	}
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return chapterCursor{}, invalidChapterCursor("the chapter cursor is invalid")
	}
	var cursor chapterCursor
	if err := json.Unmarshal(decoded, &cursor); err != nil {
		return chapterCursor{}, invalidChapterCursor("the chapter cursor is invalid")
	}
	if cursor.Version != 1 || cursor.Provider == "" || cursor.SourceID == "" ||
		cursor.EditionID == "" || cursor.Revision == "" || cursor.Offset < 0 {
		return chapterCursor{}, invalidChapterCursor("the chapter cursor is invalid")
	}
	return cursor, nil
}

func validateChapterCursor(cursor chapterCursor, source library.Source) error {
	if cursor.Provider != source.Identity.Provider ||
		cursor.SourceID != source.Identity.ID ||
		cursor.EditionID != source.EditionID ||
		source.CurrentRevision == "" ||
		cursor.Revision != source.CurrentRevision {
		return invalidChapterCursor("the chapter cursor does not match this source and revision; reload the source")
	}
	return nil
}

func invalidChapterCursor(message string) *app.AppError {
	return app.NewAppError(app.ErrInvalidArgument, message)
}
