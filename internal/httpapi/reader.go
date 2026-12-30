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
	var selection int64
	var language string
	var options bool
	for key, values := range q {
		if key == "language" {
			if len(values) != 1 || values[0] == "" {
				invalid()
				return
			}
			language = values[0]
			continue
		}
		n, err := strconv.Atoi(values[0])
		if len(values) != 1 || err != nil || n < 1 || int64(n) > 1<<53-1 || strconv.Itoa(n) != values[0] {
			invalid()
			return
		}
		switch key {
		case "selection":
			selection = int64(n)
		case "translations":
			if n != 1 {
				invalid()
				return
			}
			options = true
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
	if selection != 0 || language != "" || options {
		if number == 0 || page != 0 || options && language != "" || selection != 0 && language == "" {
			invalid()
			return
		}
		chapter, err := s.catalog.ReadChapterForReader(r.Context(), r.PathValue("id"), r.PathValue("provider"), r.PathValue("sourceId"), r.PathValue("revision"), number, limit, language, selection)
		if err != nil {
			s.writeLibraryError(w, err)
			return
		}
		writeSuccess(w, chapter)
		return
	}
	data, err := s.catalog.ReadOriginal(r.Context(), r.PathValue("id"), r.PathValue("provider"), r.PathValue("sourceId"), r.PathValue("revision"), number, page, limit)
	if err != nil {
		s.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, data)
}
