package httpapi

import (
	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/library"
	"net/http"
	"net/url"
	"strconv"
)

func (s *Server) handleDownloadPlan(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	bad := func() {
		writeError(w, http.StatusBadRequest, app.NewAppError(app.ErrInvalidArgument, "invalid download history page"))
	}
	q, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		bad()
		return
	}
	p := library.DownloadPaging{Page: 1}
	for k, v := range q {
		if len(v) != 1 || v[0] == "" {
			bad()
			return
		}
		switch k {
		case "page":
			p.Page, err = strconv.Atoi(v[0])
			if err != nil || p.Page < 1 || strconv.Itoa(p.Page) != v[0] {
				bad()
				return
			}
		case "jobs_before":
			p.JobsBefore = v[0]
		case "runs_before":
			p.RunsBefore = v[0]
		default:
			bad()
			return
		}
	}
	result, err := s.catalog.BrowserDownloads(r.Context(), r.PathValue("id"), r.PathValue("sourceId"), p)
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, result)
}

func (s *Server) handleRequestDownloads(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if r.URL.RawQuery != "" {
		writeError(w, http.StatusBadRequest, app.NewAppError(app.ErrInvalidArgument, "unexpected download query"))
		return
	}
	var a library.DownloadIntent
	if !decodeWatch(w, r, &a) {
		return
	}
	receipt, err := s.catalog.RequestBrowserDownloads(r.Context(), r.PathValue("id"), r.PathValue("sourceId"), a)
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, receipt)
}
