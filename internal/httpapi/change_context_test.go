package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func TestChangeContextBoundaries(t *testing.T) {
	srv, svc, _, secret := startLibraryServerMode(t, false)
	cookie, csrf := login(t, srv, secret)
	var got domain.ChangeContext
	inspect := func(_ http.ResponseWriter, r *http.Request) {
		got = domain.ChangeFrom(r.Context())
	}
	r := httptest.NewRequest("POST", "http://127.0.0.1/api/v1/works", nil)
	r.AddCookie(cookie)
	r.Header.Set("X-Request-ID", "same-key")
	r.Header.Set("X-Actor", "same-label")
	srv.requireMutation(inspect)(httptest.NewRecorder(), r)
	if got.Channel != "" {
		t.Fatal("CSRF required")
	}
	r.Header.Set(CSRFHeader, csrf)
	srv.requireMutation(inspect)(httptest.NewRecorder(), r)
	if got.Channel != domain.Web || got.Actor != "shared_owner" || got.RequestID == "" || got.RequestID == "same-key" {
		t.Fatalf("web %+v", got)
	}
	web := got
	r = httptest.NewRequest("POST", "http://127.0.0.1/api/v1/library/sources", nil)
	r.RemoteAddr = "127.0.0.1:9001"
	token := createKey(t, svc, store.ScopeLibraryWrite)
	r.Header.Set("Authorization", "Bearer "+token)
	srv.requireAPIKey(store.ScopeLibraryWrite, func(w http.ResponseWriter, r *http.Request) {
		inspect(w, r)
		if got.Actor != "api_key/"+apiKeyFrom(r).ID || got.Actor == "api_key/"+token {
			t.Error("wrong key identity")
		}
	})(httptest.NewRecorder(), r)
	if got.Channel != domain.MachineAPI || got.GroupID == web.GroupID {
		t.Errorf("machine context not isolated")
	}
}
