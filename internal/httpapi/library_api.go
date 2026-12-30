package httpapi

import (
	"context"
	"errors"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/HaidaDaniel/media-core/internal/acquisition"
	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/store"
)

// apiKeyContextKey carries the authenticated credential to the handler.
type apiKeyContextKey struct{}

func apiKeyFrom(r *http.Request) *store.APIKey {
	key, _ := r.Context().Value(apiKeyContextKey{}).(*store.APIKey)
	return key
}

// registerLibraryAPIRoutes wires the machine-facing Library API v1 namespace.
// It is separate from the browser session/CSRF flow: every route authenticates
// a scoped bearer key and every request is audited.
func (s *Server) registerLibraryAPIRoutes(mux *http.ServeMux) {
	read := func(next http.HandlerFunc) http.Handler {
		return s.securityMiddleware(s.requireAPIKey(store.ScopeLibraryRead, next))
	}
	write := func(next http.HandlerFunc) http.Handler {
		return s.securityMiddleware(s.requireAPIKey(store.ScopeLibraryWrite, next))
	}
	download := func(next http.HandlerFunc) http.Handler {
		return s.securityMiddleware(s.requireAPIKey(store.ScopeDownloaderWrite, next))
	}

	mux.Handle("POST /api/v1/library/sources", write(s.handleBindLibrarySource))
	mux.Handle("GET /api/v1/library/works/{workId}", read(s.handleLibraryWork))
	mux.Handle("GET /api/v1/library/editions/{editionId}", read(s.handleLibraryEdition))
	mux.Handle("GET /api/v1/library/sources/{provider}/{sourceId}", read(s.handleLibrarySource))
	mux.Handle("GET /api/v1/library/sources/{provider}/{sourceId}/revisions", read(s.handleLibrarySourceRevisions))
	mux.Handle("POST /api/v1/library/sources/{provider}/{sourceId}/revisions", write(s.handlePublishLibraryRevision))
	mux.Handle("GET /api/v1/library/sources/{provider}/{sourceId}/revisions/{revisionId}/chapters/{number}", read(s.handleLibrarySourceChapter))
	mux.Handle("GET /api/v1/library/editions/{editionId}/translations", read(s.handleLibraryTranslations))
	mux.Handle("POST /api/v1/library/editions/{editionId}/translations", write(s.handleCreateLibraryTranslation))
	mux.Handle("GET /api/v1/library/editions/{editionId}/translations/{versionId}", read(s.handleLibraryTranslation))
	mux.Handle("GET /api/v1/library/editions/{editionId}/translations/{versionId}/chapters/{number}", read(s.handleLibraryTranslationChapter))
	mux.Handle("PUT /api/v1/library/editions/{editionId}/translations/{versionId}/chapters/{number}", write(s.handlePutLibraryTranslationChapter))
	mux.Handle("POST /api/v1/library/editions/{editionId}/translations/{versionId}/finalize", write(s.handleFinalizeLibraryTranslation))
	mux.Handle("GET /api/v1/library/editions/{editionId}/translation-progress", read(s.handleLibraryTranslationProgress))
	mux.Handle("POST /api/v1/library/download-jobs", download(s.handleCreateDownloadJob))
	mux.Handle("GET /api/v1/library/download-jobs/{jobId}", download(s.handleGetDownloadJob))
	mux.Handle("POST /api/v1/library/download-jobs/{jobId}/result", download(s.handleSubmitDownloadResult))
	mux.Handle("POST /api/v1/library/download-jobs/{jobId}/run", download(s.handleRunDownloadJob))
	mux.Handle("PUT /api/v1/library/download-jobs/{jobId}/chapters/{number}", download(s.handleUploadDownloadChapter))
	mux.Handle("POST /api/v1/library/download-jobs/{jobId}/complete", download(s.handleCompleteDownloadJob))
	mux.Handle("POST /api/v1/library/acquisition/policies", write(s.handleSetAcquisitionPolicy))
	mux.Handle("GET /api/v1/library/acquisition/policies/{provider}/{sourceId}", read(s.handleGetAcquisitionPolicy))
	mux.Handle("POST /api/v1/library/acquisition/recover", download(s.handleRecoverAcquisitions))
}

// requireAPIKey authenticates a bearer key, enforces the required scope and
// the off-loopback TLS rule, then audits the request after the handler runs.
func (s *Server) requireAPIKey(scope string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		key, appErr := s.authenticateAPIKey(r, scope)
		outcome := "ok"
		if appErr != nil {
			outcome = string(appErr.Code)
			writeError(rec, appErr.Code.HTTPStatus(), appErr)
		} else {
			r = r.WithContext(context.WithValue(domain.MachineCommand(r.Context(), key.ID), apiKeyContextKey{}, key))
			next(rec, r)
			if rec.status >= http.StatusBadRequest {
				outcome = "error"
			}
		}
		audit := store.APIAuditInput{
			Scope:     scope,
			Method:    r.Method,
			Path:      r.URL.Path,
			Status:    rec.status,
			Outcome:   outcome,
			RequestID: truncateHeader(r.Header.Get("X-Request-ID")),
		}
		if key != nil {
			audit.APIKeyID = key.ID
			audit.KeyName = key.Name
		}
		if err := s.catalog.RecordAPIAudit(context.Background(), audit); err != nil {
			slog.Error("httpapi: record api audit", "error", err)
		}
	}
}

func (s *Server) authenticateAPIKey(r *http.Request, scope string) (*store.APIKey, *app.AppError) {
	token, ok := bearerToken(r)
	if !ok {
		return nil, app.NewAppError(app.ErrUnauthorized, "a bearer api key is required")
	}
	if !bearerTransportAllowed(r, s.cfg.PublicOrigin != "") {
		return nil, app.NewAppError(app.ErrForbidden, "bearer authentication requires TLS off loopback")
	}
	key, err := s.catalog.AuthenticateAPIKey(r.Context(), token)
	if err != nil {
		return nil, app.NewAppError(app.ErrStorageError, "api key verification failed")
	}
	if key == nil {
		return nil, app.NewAppError(app.ErrUnauthorized, "the api key is not valid or was revoked")
	}
	for _, granted := range key.Scopes {
		if granted == scope {
			return key, nil
		}
	}
	return key, app.NewAppError(app.ErrForbidden, "the api key does not carry the required scope")
}

func bearerToken(r *http.Request) (string, bool) {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	const prefix = "bearer "
	if len(header) <= len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return "", false
	}
	token := strings.TrimSpace(header[len(prefix):])
	if token == "" || len(token) > 512 {
		return "", false
	}
	return token, true
}

func bearerTransportAllowed(r *http.Request, behindTLSProxy bool) bool {
	if r.TLS != nil || behindTLSProxy {
		return true
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func truncateHeader(value string) string {
	value = strings.TrimSpace(value)
	if len(value) > 200 {
		return value[:200]
	}
	return value
}

// statusRecorder captures the response status for the audit row without
// changing the handler's view of the ResponseWriter.
type statusRecorder struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (w *statusRecorder) WriteHeader(status int) {
	if !w.wrote {
		w.status = status
		w.wrote = true
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusRecorder) Write(b []byte) (int, error) {
	if !w.wrote {
		w.status = http.StatusOK
		w.wrote = true
	}
	return w.ResponseWriter.Write(b)
}

func (s *Server) decodeLibraryBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := decodeBody(r, dst); err != nil {
		writeError(w, http.StatusBadRequest, app.NewAppError(app.ErrInvalidArgument, "invalid request: "+err.Error()))
		return false
	}
	return true
}

func (s *Server) writeLibraryError(w http.ResponseWriter, err error) {
	var appErr *app.AppError
	if errors.As(err, &appErr) {
		writeError(w, appErr.Code.HTTPStatus(), appErr)
		return
	}
	writeError(w, http.StatusInternalServerError, app.NewAppError(app.ErrInternalError, "library operation failed"))
}

func (s *Server) handleBindLibrarySource(w http.ResponseWriter, r *http.Request) {
	var req app.BindSourceRequest
	if !s.decodeLibraryBody(w, r, &req) {
		return
	}
	src, err := s.catalog.BindLibrarySource(r.Context(), req)
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, src)
}

func (s *Server) handlePublishLibraryRevision(w http.ResponseWriter, r *http.Request) {
	var req app.PublishRevisionRequest
	if !s.decodeLibraryBody(w, r, &req) {
		return
	}
	req.Provider = r.PathValue("provider")
	req.SourceID = r.PathValue("sourceId")
	res, err := s.catalog.PublishLibraryRevision(r.Context(), req)
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, res)
}

func (s *Server) handleLibraryWork(w http.ResponseWriter, r *http.Request) {
	view, err := s.catalog.LibraryWork(r.Context(), r.PathValue("workId"))
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, view)
}

func (s *Server) handleLibraryEdition(w http.ResponseWriter, r *http.Request) {
	view, err := s.catalog.LibraryEdition(r.Context(), r.PathValue("editionId"))
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, view)
}

func (s *Server) handleLibrarySource(w http.ResponseWriter, r *http.Request) {
	view, err := s.catalog.LibrarySource(r.Context(), r.PathValue("provider"), r.PathValue("sourceId"))
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, view)
}

func (s *Server) handleLibrarySourceRevisions(w http.ResponseWriter, r *http.Request) {
	revisions, err := s.catalog.LibrarySourceRevisions(r.Context(), r.PathValue("provider"), r.PathValue("sourceId"))
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, map[string]any{"revisions": revisions})
}

func (s *Server) handleLibrarySourceChapter(w http.ResponseWriter, r *http.Request) {
	number, ok := chapterNumber(w, r)
	if !ok {
		return
	}
	data, chapter, err := s.catalog.ReadLibrarySourceChapter(
		r.Context(), r.PathValue("provider"), r.PathValue("sourceId"), r.PathValue("revisionId"), number)
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeChapter(w, data, chapter.SourceSHA256)
}

func (s *Server) handleLibraryTranslations(w http.ResponseWriter, r *http.Request) {
	versions, err := s.catalog.LibraryTranslations(r.Context(), r.PathValue("editionId"))
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, map[string]any{"versions": versions})
}

func (s *Server) handleLibraryTranslation(w http.ResponseWriter, r *http.Request) {
	detail, err := s.catalog.LibraryTranslation(r.Context(), r.PathValue("editionId"), r.PathValue("versionId"))
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, detail)
}

func (s *Server) handleLibraryTranslationChapter(w http.ResponseWriter, r *http.Request) {
	number, ok := chapterNumber(w, r)
	if !ok {
		return
	}
	data, chapter, err := s.catalog.ReadLibraryTranslationChapter(
		r.Context(), r.PathValue("editionId"), r.PathValue("versionId"), number)
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeChapter(w, data, chapter.BlobSHA256)
}

func (s *Server) handleCreateLibraryTranslation(w http.ResponseWriter, r *http.Request) {
	var req app.CreateTranslationRequest
	if !s.decodeLibraryBody(w, r, &req) {
		return
	}
	req.EditionID = r.PathValue("editionId")
	version, err := s.catalog.CreateLibraryTranslation(r.Context(), req)
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, version)
}

func (s *Server) handlePutLibraryTranslationChapter(w http.ResponseWriter, r *http.Request) {
	number, ok := chapterNumber(w, r)
	if !ok {
		return
	}
	var req app.PutTranslationChapterRequest
	if !s.decodeLibraryBody(w, r, &req) {
		return
	}
	req.Number = number
	chapter, err := s.catalog.PutLibraryTranslationChapter(
		r.Context(), r.PathValue("editionId"), r.PathValue("versionId"), req)
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, chapter)
}

func (s *Server) handleFinalizeLibraryTranslation(w http.ResponseWriter, r *http.Request) {
	version, err := s.catalog.FinalizeLibraryTranslation(r.Context(), r.PathValue("editionId"), r.PathValue("versionId"))
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, version)
}

func (s *Server) handleLibraryTranslationProgress(w http.ResponseWriter, r *http.Request) {
	progress, err := s.catalog.LibraryTranslationProgress(r.Context(), r.PathValue("editionId"))
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, progress)
}

func (s *Server) handleCreateDownloadJob(w http.ResponseWriter, r *http.Request) {
	var req app.CreateDownloadJobRequest
	if !s.decodeLibraryBody(w, r, &req) {
		return
	}
	key := apiKeyFrom(r)
	requestedBy := "api-key"
	if key != nil {
		requestedBy = key.ID
	}
	job, err := s.catalog.CreateLibraryDownloadJob(r.Context(), req, requestedBy)
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, job)
}

func (s *Server) handleGetDownloadJob(w http.ResponseWriter, r *http.Request) {
	job, err := s.catalog.LibraryDownloadJob(r.Context(), r.PathValue("jobId"))
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, job)
}

func (s *Server) handleSubmitDownloadResult(w http.ResponseWriter, r *http.Request) {
	var req app.SubmitDownloadResultRequest
	if !s.decodeLibraryBody(w, r, &req) {
		return
	}
	job, err := s.catalog.SubmitLibraryDownloadResult(r.Context(), r.PathValue("jobId"), req)
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, job)
}

func (s *Server) handleRunDownloadJob(w http.ResponseWriter, r *http.Request) {
	result, err := s.catalog.RunLibraryDownloadJob(r.Context(), r.PathValue("jobId"))
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, result)
}

func (s *Server) handleUploadDownloadChapter(w http.ResponseWriter, r *http.Request) {
	number, ok := chapterNumber(w, r)
	if !ok {
		return
	}
	data, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, app.NewAppError(app.ErrInvalidArgument, "chapter body could not be read"))
		return
	}
	expected := strings.TrimSpace(r.Header.Get("X-Content-SHA256"))
	hash, err := s.catalog.UploadLibraryDownloadChapter(r.Context(), r.PathValue("jobId"), number, data, expected)
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, map[string]any{"number": number, "sha256": hash})
}

func (s *Server) handleCompleteDownloadJob(w http.ResponseWriter, r *http.Request) {
	var manifest acquisition.CompletionManifest
	if !s.decodeLibraryBody(w, r, &manifest) {
		return
	}
	result, err := s.catalog.CompleteLibraryDownloadJob(r.Context(), r.PathValue("jobId"), manifest)
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, result)
}

func (s *Server) handleSetAcquisitionPolicy(w http.ResponseWriter, r *http.Request) {
	var req app.AcquisitionPolicyRequest
	if !s.decodeLibraryBody(w, r, &req) {
		return
	}
	policy, err := s.catalog.SetAcquisitionPolicy(r.Context(), req)
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, policy)
}

func (s *Server) handleGetAcquisitionPolicy(w http.ResponseWriter, r *http.Request) {
	policy, err := s.catalog.GetAcquisitionPolicy(r.Context(), r.PathValue("provider"), r.PathValue("sourceId"))
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, policy)
}

func (s *Server) handleRecoverAcquisitions(w http.ResponseWriter, r *http.Request) {
	n, err := s.catalog.RecoverAcquisitions(r.Context())
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, map[string]any{"recovered": n})
}

func chapterNumber(w http.ResponseWriter, r *http.Request) (int, bool) {
	number, err := strconv.Atoi(r.PathValue("number"))
	if err != nil || number < 1 {
		writeError(w, http.StatusBadRequest, app.NewAppError(app.ErrInvalidArgument, "chapter number must be a positive integer"))
		return 0, false
	}
	return number, true
}

// writeChapter serves verified chapter bytes with their content hash and no
// caching; chapter bodies are never wrapped in the JSON envelope.
func writeChapter(w http.ResponseWriter, data []byte, sha string) {
	h := w.Header()
	h.Set("Content-Type", "text/plain; charset=utf-8")
	h.Set("X-Content-SHA256", sha)
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
