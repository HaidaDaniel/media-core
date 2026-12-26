package httpapi

import (
	"net/http"
	"net/url"
	"strconv"

	"github.com/HaidaDaniel/media-core/internal/app"
)

func (s *Server) handleReaderOriginal(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	invalid := func() {
		writeError(w, http.StatusBadRequest, app.NewAppError(app.ErrInvalidArgument, "invalid reader parameters"))
	}
	q, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		invalid()
		return
	}
	number, page, limit := 0, 0, 50
	for key, values := range q {
		n, err := strconv.Atoi(values[0])
		if len(values) != 1 || err != nil || n < 1 || int64(n) > 1<<53-1 || strconv.Itoa(n) != values[0] {
			invalid()
			return
		}
		switch key {
		case "chapter":
			number = n
		case "page":
			page = n
		case "limit":
			limit = n
		default:
			invalid()
			return
		}
	}
	data, err := s.catalog.ReadOriginal(r.Context(), r.PathValue("id"), r.PathValue("provider"), r.PathValue("sourceId"), r.PathValue("revision"), number, page, limit)
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, data)
}
