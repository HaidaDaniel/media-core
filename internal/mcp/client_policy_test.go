package mcp

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
)

type wireObject = map[string]any

func credentialCall(t *testing.T, h http.Handler, token, name string, in wireObject, status int, failed bool) wireObject {
	t.Helper()
	frame, err := json.Marshal(wireObject{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": wireObject{"name": name, "arguments": in}})
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("POST", "http://127.0.0.1/mcp", bytes.NewReader(frame))
	r.Header.Set("Authorization", "Bearer "+token)
	r.Header.Set("Accept", "application/json, text/event-stream")
	r.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	if rec.Code != status || strings.Contains(rec.Body.String(), store.ClientPrefix) || strings.Contains(rec.Body.String(), "private-label") {
		t.Fatalf("%s status %d want %d or leaked credential", name, rec.Code, status)
	}
	if status != 200 {
		return nil
	}
	var reply struct {
		Result *struct {
			Out    wireObject `json:"structuredContent"`
			Failed bool       `json:"isError"`
		} `json:"result"`
	}
	if json.Unmarshal(rec.Body.Bytes(), &reply) != nil || reply.Result == nil || reply.Result.Failed != failed {
		t.Fatalf("%s expected error %v", name, failed)
	}
	return reply.Result.Out
}

func TestAccessCredentials(t *testing.T) {
	f := startLibraryFixture(t)
	ctx := t.Context()
	h := New(f.service, nil).StreamableHTTP(HTTPOptions{SecretReader: func() ([]byte, error) { return []byte("owner"), nil }})
	issue := func(role string) (string, string) {
		c, tok, err := f.db.ManageClient(ctx, "issue", store.ClientProfile{Name: "private-label", Profile: role})
		if err != nil {
			t.Fatal(err)
		}
		return c.ID, tok
	}
	id, reader := issue("reader")
	manager, full := issue("full")
	call := func(tok, name string, in wireObject, fail bool) wireObject {
		t.Helper()
		return credentialCall(t, h, tok, name, in, 200, fail)
	}
	get := func(tok string) wireObject { return call(tok, "get_access", wireObject{}, false) }
	if s := get(reader); s["profile"] != "reader" || s["clients"] != nil || s["events"] != nil {
		t.Fatal("restricted status")
	}
	change := wireObject{"action": "assign", "client_id": id, "profile": "editor"}
	call(reader, "preview_access", change, true)
	call(full, "preview_access", wireObject{"action": "assign", "client_id": manager, "profile": "admin"}, true)
	confirm := func(in wireObject) wireObject {
		return wireObject{"preview": call(full, "preview_access", in, false), "confirm": true}
	}
	approval := confirm(change)
	call(reader, "confirm_access", approval, true)
	if get(reader)["profile"] != "reader" {
		t.Fatal("escalation")
	}
	call(full, "confirm_access", approval, false)
	if get(reader)["profile"] != "editor" {
		t.Fatal("grant unchanged")
	}
	call(full, "confirm_access", confirm(wireObject{"action": "pause"}), false)
	if get(reader)["paused"] != true {
		t.Fatal("not paused")
	}
	call(full, "preview_access", wireObject{"action": "resume"}, true)
	web := domain.Command(ctx, domain.Web)
	p, err := f.service.PreviewAccess(web, store.PolicyChange{Action: "resume"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.ConfirmAccess(web, app.AccessConfirmation{Preview: p, Confirm: true}); err != nil {
		t.Fatal(err)
	}
	if s := get(full); s["paused"] != false || len(s["events"].([]any)) != 5 {
		t.Fatal("unexpected recovery history")
	}
	if _, _, err := f.db.ManageClient(ctx, "revoke", store.ClientProfile{ID: id}); err != nil {
		t.Fatal(err)
	}
	credentialCall(t, h, reader, "get_access", wireObject{}, 401, true)
	t.Log("reader self-assignment and foreign preview denied, full assigned editor and paused, web resumed, two issues and three decisions, revoked key 401")
}
