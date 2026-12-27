package httpapi

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInboxPickerSessionAndPublication(t *testing.T) {
	srv, svc, db := startLibraryServer(t)
	headers, _ := browserSession(t, srv)
	_, edition, base := seedContent(t, svc, "picker-title", "n182a", map[int]string{1: "old"})
	root := filepath.Join(filepath.Dir(srv.cfg.StateDir), "library")
	file := filepath.Join(root, "inbox", "小説.txt")
	replace := func(body string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	replace("Local story\nfirst")
	const prefix = "/api/v1/library-browser/"
	call := func(method, path string, h map[string]string, body any, status int) map[string]any {
		t.Helper()
		r, raw := doJSON(t, srv, method, prefix+path, h, body)
		if r.StatusCode != status || strings.Contains(string(raw), root) {
			t.Fatalf("%s %s: %d want %d, %s", method, path, r.StatusCode, status, raw)
		}
		if status != 200 {
			return nil
		}
		return expectSuccess(t, r, raw)
	}
	pick := func() string {
		t.Helper()
		list := call("GET", "inbox", headers, nil, 200)
		entries := list["entries"].([]any)
		if len(entries) != 1 || list["truncated"] != false {
			t.Fatalf("unexpected entries: %v", list)
		}
		e := entries[0].(map[string]any)
		handle, _ := e["handle"].(string)
		if len(handle) != 64 || e["label"] != "小説.txt" || e["format"] != "txt" || len(e) != 3 {
			t.Fatalf("unexpected item %v", e)
		}
		return handle
	}
	handle := pick()
	call("GET", "inbox", nil, nil, 401)
	call("GET", "inbox", map[string]string{"Authorization": "Bearer synthetic"}, nil, 401)
	call("GET", "inbox?path=anything", headers, nil, 400)
	call("POST", "import-preview", headers, map[string]any{"entry_handle": "../other"}, 400)
	call("POST", "import-preview", headers, map[string]any{"entry_handle": handle, "name": "小説.txt"}, 400)
	inspect := func(h string) map[string]any {
		v := call("POST", "import-preview", headers, map[string]any{"entry_handle": h, "provider": "narou", "source_id": "n182a"}, 200)
		if v["edition_id"] != edition || v["base_revision"] != base {
			t.Fatalf("preview %v", v)
		}
		return map[string]any{"provider": "narou", "source_id": "n182a", "edition_id": edition, "base_revision": base, "preview_id": v["preview_id"], "entry_handle": h, "title": v["title"], "language": v["language"]}
	}
	body := inspect(handle)
	if err := os.Rename(file, file+".paused"); err != nil {
		t.Fatal(err)
	}
	call("POST", "import", headers, body, 409)
	call("POST", "import-preview", headers, map[string]any{"entry_handle": handle}, 409)
	replace("Local story\nchanged")
	call("POST", "import", headers, body, 409)
	current := func() string {
		var id string
		if err := db.DB().QueryRow("SELECT current_revision FROM content_sources WHERE external_id='n182a'").Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	if current() != base {
		t.Fatal("published stale entry")
	}
	fresh := pick()
	if fresh == handle {
		t.Fatal("stale handle reused")
	}
	body = inspect(fresh)
	first := call(http.MethodPost, "import", headers, body, 200)
	replay := call(http.MethodPost, "import", headers, body, 200)
	if current() == base || current() != first["revision_id"] || replay["status"] != "already_present" || replay["revision_id"] != first["revision_id"] {
		t.Fatalf("first=%v replay=%v", first, replay)
	}
}
