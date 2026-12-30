package httpapi

import (
	"github.com/HaidaDaniel/media-core/internal/app"
	"net/http"
	"net/url"
	"strconv"
)

func (s *Server) handleReadingAnchor(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	var out app.ReadingStatus
	var err error
	invalid := func() {
		writeError(w, 400, app.NewAppError(app.ErrInvalidArgument, "invalid reading anchor parameters"))
	}
	id := r.PathValue("id")
	if r.Method == http.MethodPost {
		if r.URL.RawQuery != "" {
			invalid()
			return
		}
		var req app.SaveAnchorRequest
		if e := decodeMutationBody(r, &req); e != nil {
			writeError(w, 400, e)
			return
		}
		out, err = s.catalog.SaveReadingAnchor(r.Context(), id, req, trustedActor())
	} else {
		var scope *app.AnchorScope
		if r.URL.RawQuery != "" {
			q, e := url.ParseQuery(r.URL.RawQuery)
			if e != nil || len(q) != 3 || len(q["provider"]) != 1 || len(q["source_id"]) != 1 || len(q["selection"]) != 1 {
				invalid()
				return
			}
			selection, e := strconv.ParseInt(q.Get("selection"), 10, 64)
			if e != nil || selection < 0 || strconv.FormatInt(selection, 10) != q.Get("selection") {
				invalid()
				return
			}
			scope = &app.AnchorScope{Provider: q.Get("provider"), SourceID: q.Get("source_id"), Selection: selection}
		}
		out, err = s.catalog.ReadingStatus(r.Context(), id, scope)
	}
	if err != nil {
		ae := catalogTyped(err)
		writeError(w, ae.Code.HTTPStatus(), ae)
		return
	}
	writeSuccess(w, out)
}
