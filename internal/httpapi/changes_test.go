package httpapi

import (
	"net/http"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func TestHTTPChangeBoundary(t *testing.T) {
	var ed *string
	srv := startCatalogServer(t, func(s *app.Service) {
		_, ed = seedWork(t, s, "changes", []store.TitleInput{titleInput("Changes", domain.TitleOriginal)}, appKind(domain.KindManga))
	})
	secret, err := ReadOwnerSecretHex(srv.cfg.StateDir)
	if err != nil {
		t.Fatal(err)
	}
	cookie, csrf := login(t, srv, secret)
	for _, path := range []string{"/api/v1/changes/preview", "/api/v1/changes/confirm"} {
		resp, _ := doJSON(t, srv, http.MethodPost, path, nil, map[string]any{})
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatal(resp.StatusCode)
		}
		resp, raw := catalogWrite(t, srv, cookie, "", http.MethodPost, path, map[string]any{})
		expectFailure(t, resp, raw, 403, string(app.ErrForbidden))
		resp, raw = catalogWrite(t, srv, cookie, csrf, http.MethodPost, path, map[string]any{"actor": "owner", "restore": "spoof"})
		expectFailure(t, resp, raw, 400, string(app.ErrInvalidArgument))
	}
	intent := map[string]any{"edits": []map[string]any{{"edition_id": *ed, "base_revision": 0, "operation": "rating_set", "rating": 8}}}
	resp, raw := catalogWrite(t, srv, cookie, csrf, http.MethodPost, "/api/v1/changes/preview", intent)
	p := expectSuccess(t, resp, raw)
	input := map[string]any{"intent": intent, "confirm": true, "request_id": "changes-web", "token": p["token"]}
	resp, raw = catalogWrite(t, srv, cookie, csrf, http.MethodPost, "/api/v1/changes/confirm", input)
	out := expectSuccess(t, resp, raw)
	if out["changes"].([]any)[0].(map[string]any)["after"].(map[string]any)["value"] != "8" {
		t.Fatal(out)
	}
}
