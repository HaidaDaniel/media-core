package httpapi

import (
	"encoding/json"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"net/http"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/library"
)

// Browser-facing content-library routes reuse the same application services
// as the machine Library API. They never accept a bearer key: every route is
// behind the live-session boundary, and mutations additionally require the
// exact Origin and per-session CSRF token. The machine namespace remains
// bearer-only and is unchanged by these handlers.

func (s *Server) registerBrowserLibraryRoutes(mux *http.ServeMux) {
	if s.catalog == nil {
		return
	}
	read := func(next http.HandlerFunc) http.Handler {
		return s.securityMiddleware(s.requireSession(next))
	}
	write := func(next http.HandlerFunc) http.Handler {
		return s.securityMiddleware(s.requireMutation(next))
	}
	s.registerWatchRoutes(mux, read, write)
	mux.Handle("POST /api/v1/library-browser/editions/{id}/book-export/preview", write(s.handleBookPreview))
	mux.Handle("POST /api/v1/library-browser/editions/{id}/book-export", write(s.handleBookDownload))
	mux.Handle("GET /api/v1/library-browser/editions/{id}/bookmarks", read(s.handleBookmarks))
	mux.Handle("POST /api/v1/library-browser/editions/{id}/bookmarks", write(s.handleBookmarks))
	mux.Handle("GET /api/v1/library-browser/editions/{id}/reading-anchor", read(s.handleReadingAnchor))
	mux.Handle("POST /api/v1/library-browser/editions/{id}/reading-anchor", write(s.handleReadingAnchor))
	mux.Handle("GET /api/v1/library-browser/editions/{id}/downloads/{sourceId}", read(s.handleDownloadPlan))
	mux.Handle("POST /api/v1/library-browser/editions/{id}/downloads/{sourceId}", write(s.handleRequestDownloads))
	mux.Handle("GET /api/v1/library-browser/status", read(s.handleBrowserLibraryStatus))
	mux.Handle("GET /api/v1/library-browser/editions/{id}/reader/{provider}/{sourceId}/{revision}", read(s.handleReaderOriginal))
	mux.Handle("GET /api/v1/library-browser/works/{id}", read(s.handleBrowserLibraryWork))
	mux.Handle("GET /api/v1/library-browser/editions/{id}", read(s.handleBrowserLibraryEdition))
	mux.Handle("GET /api/v1/library-browser/sources/{provider}/{sourceId}", read(s.handleBrowserLibrarySource))
	mux.Handle("GET /api/v1/library-browser/editions/{id}/translations", read(s.handleBrowserLibraryTranslations))
	mux.Handle("GET /api/v1/library-browser/editions/{id}/translation-progress", read(s.handleBrowserLibraryProgress))
	mux.Handle("GET /api/v1/library-browser/download-jobs/{id}", read(s.handleBrowserLibraryJob))
	mux.Handle("POST /api/v1/library-browser/sources", write(s.handleBrowserBindSource))
	mux.Handle("GET /api/v1/library-browser/inbox", read(s.handleBrowserInbox))
	mux.Handle("POST /api/v1/library-browser/import", write(s.handleBrowserImport))
	mux.Handle("POST /api/v1/library-browser/import-preview", read(s.handleBrowserImportPreview))
	mux.Handle("POST /api/v1/library-browser/download-jobs", write(s.handleBrowserCreateJob))
	mux.Handle("POST /api/v1/library-browser/acquisition/policies", write(s.handleBrowserSetPolicy))
	mux.Handle("POST /api/v1/library-browser/translations", write(s.handleBrowserCreateTranslation))
	mux.Handle("POST /api/v1/library-browser/translations/import", write(s.handleBrowserImportTranslation))
}

func (s *Server) handleBrowserLibraryStatus(w http.ResponseWriter, r *http.Request) {
	// These are local settings, not a remote health check. A standalone
	// acquire tick can use its own configuration and permissions.
	writeSuccess(w, map[string]bool{
		"configured":                  s.catalog.LibraryEnabled(),
		"library_root_configured":     s.catalog.LibraryEnabled(),
		"watcher_configured":          s.cfg.Watcher.Endpoint != "" && s.cfg.Watcher.TokenFile != "",
		"watcher_sync_configured":     s.cfg.AcquireSyncMCP,
		"narou_downloader_configured": s.cfg.NarouDownloaderScript != "",
	})
}

func (s *Server) handleBrowserLibraryWork(w http.ResponseWriter, r *http.Request) {
	view, err := s.catalog.LibraryWork(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, view)
}

func (s *Server) handleBrowserLibraryEdition(w http.ResponseWriter, r *http.Request) {
	view, err := s.catalog.LibraryEdition(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, view)
}

func (s *Server) handleBrowserLibrarySource(w http.ResponseWriter, r *http.Request) {
	view, err := s.catalog.LibrarySource(r.Context(), r.PathValue("provider"), r.PathValue("sourceId"))
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, view)
}

func (s *Server) handleBrowserLibraryTranslations(w http.ResponseWriter, r *http.Request) {
	view, err := s.catalog.LibraryTranslations(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, view)
}

func (s *Server) handleBrowserLibraryProgress(w http.ResponseWriter, r *http.Request) {
	view, err := s.catalog.LibraryTranslationProgress(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, view)
}

func (s *Server) handleBrowserLibraryJob(w http.ResponseWriter, r *http.Request) {
	job, err := s.catalog.LibraryDownloadJob(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, job)
}

func (s *Server) decodeBrowserBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, app.NewAppError(app.ErrInvalidArgument, "invalid request body"))
		return false
	}
	return true
}

func (s *Server) handleBrowserBindSource(w http.ResponseWriter, r *http.Request) {
	var req app.BindSourceRequest
	if !s.decodeBrowserBody(w, r, &req) {
		return
	}
	src, err := s.catalog.BindLibrarySource(r.Context(), req)
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, src)
}

func (s *Server) handleBrowserInbox(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.URL.RawQuery != "" {
		s.writeLibraryError(w, app.NewAppError(app.ErrInvalidArgument, "the inbox accepts no parameters"))
		return
	}
	list, err := s.catalog.BrowserInbox(r.Context())
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, list)
}

func (s *Server) handleBrowserImport(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name               string  `json:"name"`
		EntryHandle        *string `json:"entry_handle"`
		Provider           string  `json:"provider"`
		SourceID           string  `json:"source_id"`
		Language           string  `json:"language"`
		Title              string  `json:"title"`
		DryRun             bool    `json:"dry_run"`
		OverrideDuplicates bool    `json:"override_duplicates"`
		EditionID          string  `json:"edition_id"`
		PreviewID          string  `json:"preview_id"`
		BaseRevision       string  `json:"base_revision"`
	}
	if !s.decodeBrowserBody(w, r, &req) {
		return
	}
	name, err := s.catalog.BrowserInboxName(r.Context(), req.Name, req.EntryHandle)
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	res, err := s.catalog.BrowserImportInbox(domain.AsImport(r.Context()), library.InboxImportRequest{
		Name: name, Provider: req.Provider, SourceID: req.SourceID,
		Language: req.Language, Title: req.Title, DryRun: req.DryRun,
		OverrideDuplicates: req.OverrideDuplicates,
		EditionID:          req.EditionID, PreviewID: req.PreviewID, BaseRevision: req.BaseRevision,
	})
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, res)
}

// handleBrowserImportPreview inspects one inbox entry. It is session-gated
// like the read routes: preview never publishes or quarantines.
func (s *Server) handleBrowserImportPreview(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string  `json:"name"`
		EntryHandle *string `json:"entry_handle"`
		Provider    string  `json:"provider"`
		SourceID    string  `json:"source_id"`
	}
	if !s.decodeBrowserBody(w, r, &req) {
		return
	}
	name, err := s.catalog.BrowserInboxName(r.Context(), req.Name, req.EntryHandle)
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	if req.Provider != "" || req.SourceID != "" {
		preview, err := s.catalog.BrowserPreviewBoundInbox(r.Context(), name, req.Provider, req.SourceID)
		if err != nil {
			s.writeLibraryError(w, err)
			return
		}
		if req.EntryHandle != nil {
			preview.HideExcludedInboxLabels()
		}
		writeSuccess(w, preview)
		return
	}
	preview, err := s.catalog.BrowserPreviewInboxImport(r.Context(), name)
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	if req.EntryHandle != nil {
		preview.HideExcludedInboxLabels()
	}
	writeSuccess(w, preview)
}

// handleBrowserImportTranslation binds one imported external translation
// to an operator-confirmed existing source revision.
func (s *Server) handleBrowserImportTranslation(w http.ResponseWriter, r *http.Request) {
	var req app.BrowserImportExternalTranslationRequest
	if !s.decodeBrowserBody(w, r, &req) {
		return
	}
	version, err := s.catalog.BrowserImportExternalTranslation(domain.AsImport(r.Context()), req)
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, version)
}

func (s *Server) handleBrowserCreateJob(w http.ResponseWriter, r *http.Request) {
	var req app.CreateDownloadJobRequest
	if !s.decodeBrowserBody(w, r, &req) {
		return
	}
	job, err := s.catalog.CreateLibraryDownloadJob(r.Context(), req, "browser-owner")
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, job)
}

func (s *Server) handleBrowserSetPolicy(w http.ResponseWriter, r *http.Request) {
	var req app.AcquisitionPolicyRequest
	if !s.decodeBrowserBody(w, r, &req) {
		return
	}
	policy, err := s.catalog.SetAcquisitionPolicy(r.Context(), req)
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, policy)
}

func (s *Server) handleBrowserCreateTranslation(w http.ResponseWriter, r *http.Request) {
	var req app.CreateTranslationRequest
	if !s.decodeBrowserBody(w, r, &req) {
		return
	}
	version, err := s.catalog.CreateLibraryTranslation(r.Context(), req)
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, version)
}
