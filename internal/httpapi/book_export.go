package httpapi

import (
	"net/http"
	"strconv"

	"github.com/HaidaDaniel/media-core/internal/app"
)

func (s *Server) bookExport(w http.ResponseWriter, r *http.Request, preview bool) {
	w.Header().Set("Cache-Control", "private, no-store")
	if r.URL.RawQuery != "" {
		writeError(w, 400, app.NewAppError(app.ErrInvalidArgument, "unexpected export parameters"))
		return
	}
	session, e := s.currentSession(r)
	if e != nil {
		writeError(w, e.Code.HTTPStatus(), e)
		return
	}
	caller, id := "web/"+session.ID, r.PathValue("id")
	if preview {
		var sel app.BookSelection
		if err := decodeMutationBody(r, &sel); err != nil {
			writeError(w, 400, err)
			return
		}
		plan, err := s.catalog.PreviewBookExport(r.Context(), caller, id, sel)
		if err != nil {
			s.writeLibraryError(w, err)
			return
		}
		writeSuccess(w, plan)
		return
	}
	var req app.BookExportRequest
	if err := decodeMutationBody(r, &req); err != nil {
		writeError(w, 400, err)
		return
	}
	file, err := s.catalog.ExportBook(r.Context(), caller, id, req)
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	current, e := s.currentSession(r)
	if e != nil || current.ID != session.ID {
		writeError(w, 401, app.NewAppError(app.ErrUnauthorized, "session ended"))
		return
	}
	w.Header().Set("Content-Type", file.MIME)
	w.Header().Set("Content-Disposition", `attachment; filename="`+file.Name+`"`)
	w.Header().Set("Content-Length", strconv.Itoa(len(file.Data)))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(file.Data)
}

func (s *Server) handleBookPreview(w http.ResponseWriter, r *http.Request) { s.bookExport(w, r, true) }
func (s *Server) handleBookDownload(w http.ResponseWriter, r *http.Request) {
	s.bookExport(w, r, false)
}
