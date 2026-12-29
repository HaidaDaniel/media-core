package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/watcher"
)

type watchRoutes struct {
	*Server
	mutation sync.Mutex
}

func (s *Server) registerWatchRoutes(mux *http.ServeMux, read, write func(http.HandlerFunc) http.Handler) {
	h := &watchRoutes{Server: s}
	mux.Handle("GET /api/v1/library-browser/watch/overview", read(h.overview))
	mux.Handle("GET /api/v1/library-browser/editions/{id}/watch/{sourceId}/history", read(h.history))
	mux.Handle("POST /api/v1/library-browser/watch/preview", write(h.preview))
	mux.Handle("POST /api/v1/library-browser/watch/confirm", write(h.serial(h.confirm)))
	mux.Handle("GET /api/v1/library-browser/editions/{id}/watch/{sourceId}", read(h.status))
	mux.Handle("POST /api/v1/library-browser/editions/{id}/watch/{sourceId}", write(h.serial(h.change)))
}

// Only one browser mutation can be between the external operation and
// local confirmation. A competing click must refresh instead of queuing.
func (h *watchRoutes) serial(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !h.mutation.TryLock() {
			writeError(w, http.StatusConflict, app.NewAppError(app.ErrConflict, "watch operation in progress, refresh before retrying"))
			return
		}
		defer h.mutation.Unlock()
		next(w, r)
	}
}

// Reject duplicate keys as well as unknown keys and trailing values. The
// flat payloads contain identities and explicit confirmation flags.
func decodeWatch(w http.ResponseWriter, r *http.Request, dst any) bool {
	invalid := func() bool {
		writeError(w, http.StatusBadRequest, app.NewAppError(app.ErrInvalidArgument, "invalid watch request"))
		return false
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	if err != nil {
		return invalid()
	}
	d := json.NewDecoder(bytes.NewReader(body))
	if token, err := d.Token(); err != nil || token != json.Delim('{') {
		return invalid()
	}
	seen := map[string]bool{}
	for d.More() {
		name, err := d.Token()
		k, ok := name.(string)
		if err != nil || !ok || strings.ToLower(k) != k || seen[k] {
			return invalid()
		}
		seen[k] = true
		var raw json.RawMessage
		if d.Decode(&raw) != nil || string(raw) == "null" {
			return invalid()
		}
	}
	d = json.NewDecoder(bytes.NewReader(body))
	d.DisallowUnknownFields()
	if d.Decode(dst) != nil || d.Decode(new(any)) != io.EOF {
		return invalid()
	}
	return true
}

func (h *watchRoutes) client() *watcher.Client {
	c, _ := watcher.New(h.cfg.Watcher) // Invalid or absent configuration stays disabled.
	return c
}

func (h *watchRoutes) reply(w http.ResponseWriter, v app.WatchView, err error) {
	if err != nil {
		h.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, v)
}

func (h *watchRoutes) preview(w http.ResponseWriter, r *http.Request) {
	var req app.WatchBook
	if !decodeWatch(w, r, &req) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	v, err := h.catalog.PreviewWatch(ctx, h.client(), req)
	h.reply(w, v, err)
}

func (h *watchRoutes) confirm(w http.ResponseWriter, r *http.Request) {
	var req app.WatchConfirmation
	if !decodeWatch(w, r, &req) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	v, err := h.catalog.ConfirmWatch(ctx, h.client(), req, trustedActor())
	h.reply(w, v, err)
}

func (h *watchRoutes) status(w http.ResponseWriter, r *http.Request) {
	v, err := h.catalog.WatchStatus(r.Context(), h.client(), r.PathValue("id"), r.PathValue("sourceId"))
	h.reply(w, v, err)
}

func (h *watchRoutes) overview(w http.ResponseWriter, r *http.Request) {
	v, err := h.catalog.WatchOverview(r.Context(), h.client())
	if err != nil {
		h.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, v)
}

func (h *watchRoutes) history(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 22*time.Second)
	defer cancel()
	v, err := h.catalog.WatchHistory(ctx, h.client(), r.PathValue("id"), r.PathValue("sourceId"))
	if err != nil {
		h.writeLibraryError(w, err)
		return
	}
	writeSuccess(w, v)
}

func (h *watchRoutes) change(w http.ResponseWriter, r *http.Request) {
	var req app.WatchAction
	if !decodeWatch(w, r, &req) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()
	v, err := h.catalog.ChangeWatch(ctx, h.client(), r.PathValue("id"), r.PathValue("sourceId"), req)
	h.reply(w, v, err)
}
