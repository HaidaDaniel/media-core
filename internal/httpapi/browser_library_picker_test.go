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

func TestPickedInboxDuplicateLabelsKeepOriginalConsent(t *testing.T) {
	srv, svc, _ := startLibraryServer(t)
	headers, _ := browserSession(t, srv)
	_, edition, base := seedContent(t, svc, "picker-label", "n182b", map[int]string{1: "old"})
	inbox := filepath.Join(filepath.Dir(srv.cfg.StateDir), "library", "inbox")
	const unsafe = "skip\u202e.txt"
	for _, name := range []string{"Pick.txt", "other.txt", ".hidden.txt", unsafe} {
		if err := os.WriteFile(filepath.Join(inbox, name), []byte("Unique staged title\nnew"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const prefix = "/api/v1/library-browser/"
	response, raw := doJSON(t, srv, "GET", prefix+"inbox", headers, nil)
	list := expectSuccess(t, response, raw)["entries"].([]any)
	if len(list) != 2 || list[0].(map[string]any)["label"] != "Pick.txt" {
		t.Fatalf("unexpected choices %v", list)
	}
	handle := list[0].(map[string]any)["handle"]
	preview := func(body map[string]any, wantHidden int) map[string]any {
		t.Helper()
		r, data := doJSON(t, srv, "POST", prefix+"import-preview", headers, body)
		v := expectSuccess(t, r, data)
		duplicates := v["duplicates"].([]any)
		hidden, visible := 0, 0
		for _, value := range duplicates {
			d := value.(map[string]any)
			if d["where"] != "staged" {
				t.Fatalf("unexpected %v", d)
			}
			if d["name"] == nil {
				hidden++
			}
			if d["name"] == "other.txt" {
				visible++
			}
		}
		if len(duplicates) != 3 || hidden != wantHidden || visible != 1 {
			t.Fatalf("duplicates=%v want %d withheld", duplicates, wantHidden)
		}
		return v
	}
	preview(map[string]any{"name": "Pick.txt"}, 0)
	preview(map[string]any{"entry_handle": handle}, 2)
	target := map[string]any{"entry_handle": handle, "provider": "narou", "source_id": "n182b"}
	request := func() map[string]any {
		p := preview(target, 2)
		return map[string]any{"provider": "narou", "source_id": "n182b", "entry_handle": handle,
			"edition_id": edition, "base_revision": base, "preview_id": p["preview_id"], "language": p["language"],
			"title": p["title"], "override_duplicates": true}
	}
	stale := request()
	if err := os.Rename(filepath.Join(inbox, ".hidden.txt"), filepath.Join(inbox, ".private.txt")); err != nil {
		t.Fatal(err)
	}
	r, _ := doJSON(t, srv, "POST", prefix+"import", headers, stale)
	if r.StatusCode != 409 {
		t.Fatalf("changed withheld candidate accepted: %d", r.StatusCode)
	}
	fresh := request()
	r, raw = doJSON(t, srv, "POST", prefix+"import", headers, fresh)
	if got := expectSuccess(t, r, raw)["status"]; got != "imported" {
		t.Fatalf("result=%v", got)
	}
}
