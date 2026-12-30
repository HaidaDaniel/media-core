package mcp

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func TestClientHTTPAttribution(t *testing.T) {
	f := startLibraryFixture(t)
	ctx := t.Context()
	h := New(f.service, nil).StreamableHTTP(HTTPOptions{SecretReader: func() ([]byte, error) { return []byte("owner"), nil }})
	send := func(token, body string, want int) string {
		t.Helper()
		r := httptest.NewRequest("POST", "http://127.0.0.1/mcp", strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+token)
		r.Header.Set("Accept", "application/json, text/event-stream")
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		text := w.Body.String()
		if w.Code != want || strings.Contains(text, store.ClientPrefix) || strings.Contains(text, "private-label") {
			t.Fatalf("status %d want %d or credential disclosure", w.Code, want)
		}
		if want == 200 && (!strings.Contains(text, `"result"`) || strings.Contains(text, `"isError":true`)) {
			t.Fatal("unexpected call failure")
		}
		return text
	}
	list := `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`
	owner := send("owner", list, 200)
	api, err := f.db.CreateAPIKey(ctx, "machine", []string{store.ScopeLibraryRead})
	if err != nil {
		t.Fatal(err)
	}
	send(api.Key, list, 401)
	send("unrecognized", list, 401)
	send(store.ClientPrefix+strings.Repeat("f", 64), list, 401)
	for _, profile := range []string{"full", "admin"} {
		client, token, err := f.db.ManageClient(ctx, "issue", store.ClientProfile{Name: "private-label", Profile: profile})
		if err != nil {
			t.Fatal(err)
		}
		if k, err := f.db.AuthenticateAPIKey(ctx, token); err != nil || k != nil {
			t.Fatal("cross-purpose authentication")
		}
		for i := range 2 {
			if send(token, list, 200) != owner {
				t.Fatal("capabilities differ")
			}
			who := fmt.Sprintf("%s-model-%d", profile, i)
			send(token, fmt.Sprintf(`{"jsonrpc":"2.0","id":2,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":%q,"version":"1"}}}`, who), 200)
			body := fmt.Sprintf(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"create_entry","arguments":{"request_id":%q,"actor":{"principal":%q,"origin":"user"},"titles":[{"text":%q,"kind":"original","provenance":"manual"}]}}}`, who, who, who)
			send(token, body, 200)
			if i == 0 {
				old := token
				_, token, err = f.db.ManageClient(ctx, "rotate", store.ClientProfile{ID: client.ID, Name: "renamed"})
				if err != nil {
					t.Fatal(err)
				}
				send(old, list, 401)
			}
		}
		page, err := f.service.ListChanges(ctx, app.TimelineQuery{Actor: "mcp_client/" + client.ID})
		if err != nil || len(page.Items) != 2 {
			t.Fatalf("actor attribution lost after rotation: %d %v", len(page.Items), err)
		}
		raw, _ := json.Marshal(page)
		if strings.Contains(string(raw), "model-") || strings.Contains(string(raw), "private-label") || strings.Contains(string(raw), token) {
			t.Fatal("untrusted actor or secret entered timeline")
		}
		if _, _, err = f.db.ManageClient(ctx, "revoke", store.ClientProfile{ID: client.ID}); err != nil {
			t.Fatal(err)
		}
		send(token, list, 401)
	}
	t.Log("full and admin match owner, two changes per stable actor, old/revoked/Library credentials refused")
}
