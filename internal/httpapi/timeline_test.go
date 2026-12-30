package httpapi

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func TestHTTPTimeline(t *testing.T) {
	var work, other string
	srv := startCatalogServer(t, func(s *app.Service) {
		work, _ = seedWork(t, s, "timeline", []store.TitleInput{titleInput("History", domain.TitleOriginal)}, appKind(domain.KindManga))
		other, _ = seedWork(t, s, "timeline-b", []store.TitleInput{titleInput("Second", domain.TitleOriginal)}, appKind(domain.KindManga))
	})
	secret, err := ReadOwnerSecretHex(srv.cfg.StateDir)
	if err != nil {
		t.Fatal(err)
	}
	cookie, _ := login(t, srv, secret)
	const path = "/api/v1/changes"
	resp, raw := catalogGet(t, srv, cookie, path+"?limit=1")
	data := expectSuccess(t, resp, raw)
	items := data["items"].([]any)
	if len(items) != 1 || data["legacy_complete"] != false || data["coverage_since"] == nil || strings.Contains(string(raw), "request_id") {
		t.Fatal("page", data)
	}
	seq := items[0].(map[string]any)["seq"].(float64)
	detail := fmt.Sprintf("%s/%.0f", path, seq)
	resp, raw = catalogGet(t, srv, cookie, detail)
	if expectSuccess(t, resp, raw)["change"].(map[string]any)["seq"] != seq {
		t.Fatal("missing detail")
	}
	for _, p := range []string{path, detail} {
		resp, _ = doJSON(t, srv, "GET", p, nil, nil)
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatal("unauthenticated", resp.StatusCode)
		}
	}
	cursor := url.QueryEscape(data["next_cursor"].(string))
	for _, q := range []string{"?limit=1&work_id=" + work + "&cursor=" + cursor, "?limit=1&limit=2", "?work_id=" + work + "&work_id=" + other, "?unexpected=x", "?channel=other", "?limit=1&cursor=!"} {
		resp, raw = catalogGet(t, srv, cookie, path+q)
		expectFailure(t, resp, raw, 400, string(app.ErrInvalidArgument))
	}
}
