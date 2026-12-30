package httpapi

import (
	"net/http"
	"net/url"
	"strconv"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func (s *Server) handleProposals(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	values, err := url.ParseQuery(r.URL.RawQuery)
	invalid := func() {
		writeError(w, http.StatusBadRequest, app.NewAppError(app.ErrInvalidArgument, "expected optional status and before cursor"))
	}
	if err != nil {
		invalid()
		return
	}
	q := store.ProposalQuery{Status: values.Get("status")}
	for key, list := range values {
		if len(list) != 1 || list[0] == "" || key != "before" && key != "status" {
			invalid()
			return
		}
		if key == "before" {
			q.Before, err = strconv.ParseInt(list[0], 10, 64)
			if err != nil {
				invalid()
				return
			}
		}
	}
	page, err := s.catalog.ListProposals(r.Context(), q)
	if err != nil {
		problem := catalogTyped(err)
		writeError(w, problem.Code.HTTPStatus(), problem)
		return
	}
	writeSuccess(w, page)
}
