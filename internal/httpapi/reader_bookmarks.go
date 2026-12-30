package httpapi

import (
	"net/http"

	"github.com/HaidaDaniel/media-core/internal/app"
)

func (s *Server) handleBookmarks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if r.URL.RawQuery != "" {
		writeError(w, 400, app.NewAppError(app.ErrInvalidArgument, "unexpected bookmark parameters"))
		return
	}
	id := r.PathValue("id")
	var out any
	var err error
	if r.Method == http.MethodPost {
		var req app.BookmarkRequest
		if e := decodeMutationBody(r, &req); e != nil {
			writeError(w, 400, e)
			return
		}
		out, err = s.catalog.ChangeBookmark(r.Context(), id, req, trustedActor())
	} else {
		out, err = s.catalog.ListBookmarks(r.Context(), id)
	}
	if err != nil {
		ae := catalogTyped(err)
		writeError(w, ae.Code.HTTPStatus(), ae)
		return
	}
	writeSuccess(w, out)
}
