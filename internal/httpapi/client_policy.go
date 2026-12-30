package httpapi

import (
	"github.com/HaidaDaniel/media-core/internal/app"
	"net/http"
	"net/url"
)

func (s *Server) handleAccess(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	q, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || len(q) > 0 && (len(q) != 1 || len(q["work_id"]) != 1 || q.Get("work_id") == "") {
		writeError(w, http.StatusBadRequest, app.NewAppError(app.ErrInvalidArgument, "expected optional work_id"))
		return
	}
	out, err := s.catalog.AccessStatus(r.Context(), q.Get("work_id"))
	if err != nil {
		problem := catalogTyped(err)
		writeError(w, problem.Code.HTTPStatus(), problem)
		return
	}
	writeSuccess(w, out)
}
