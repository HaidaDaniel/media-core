package mcp

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
)

type inboxArgs = map[string]any

func staged(t *testing.T) (*inventoryEnv, string, inboxArgs) {
	e := openInventoryEnv(t, "", "", true, RuntimeConfig{}, true)
	w := seedWork(t, e.db, store.TitleInput{Text: "Imported", Kind: domain.TitleOriginal, Provenance: "manual"})
	ed := seedEdition(t, e.db, w, domain.KindBook)
	dest := inboxArgs{"work_id": w, "edition_id": ed, "provider": "local", "source_id": "one"}
	dir := filepath.Join(e.root, "inbox", "Test")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "0001.txt")
	if err := os.WriteFile(path, []byte("sample"), 0600); err != nil {
		t.Fatal(err)
	}
	return e, path, dest
}
func bindInbox(t *testing.T, e *inventoryEnv, dest inboxArgs) {
	t.Helper()
	args := inboxArgs{"title": "Sample", "language": "ja", "confirm": true}
	for k, v := range dest {
		args[k] = v
	}
	var result library.Source
	for range 2 {
		inventoryDecode(t, e.call("bind_library_source", args), &result)
		if result.EditionID != dest["edition_id"] {
			t.Fatal(result)
		}
	}
}
func TestMCPStagedBook(t *testing.T) {
	e, path, dest := staged(t)
	var list library.InboxListing
	inventoryDecode(t, e.call("list_inbox", inboxArgs{}), &list)
	if len(list.Entries) != 1 || list.Entries[0].Label != "Test" {
		t.Fatal(list)
	}
	bindInbox(t, e, dest)
	var summary inboxArgs
	inventoryDecode(t, e.call("preview_inbox", inboxArgs{"name": "Test"}), &summary)
	if summary["choice"] != nil || summary["chapters"] != float64(1) {
		t.Fatal("unbound preview")
	}
	dest["entry_handle"] = list.Entries[0].Handle
	inventoryDecode(t, e.call("preview_inbox", dest), &summary)
	req := inboxArgs{"choice": summary["choice"], "confirm": true, "dry_run": true}
	var result library.InboxImportResult
	inventoryDecode(t, e.call("import_inbox", req), &result)
	if result.Status != "validated" {
		t.Fatal(result)
	}
	req["dry_run"] = false
	if err := os.WriteFile(path, []byte("change"), 0600); err != nil {
		t.Fatal(err)
	}
	if !e.call("import_inbox", req).IsError {
		t.Fatal("replacement accepted")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "change" {
		t.Fatal(err)
	}
	inventoryDecode(t, e.call("preview_inbox", dest), &summary)
	req["choice"] = summary["choice"]
	req["confirm"] = false
	if !e.call("import_inbox", req).IsError {
		t.Fatal("implicit publication")
	}
	req["confirm"] = true
	inventoryDecode(t, e.call("import_inbox", req), &result)
	first := result.RevisionID
	if result.Status != "imported" || first == "" {
		t.Fatal(result)
	}
	inventoryDecode(t, e.call("import_inbox", req), &result)
	if result.Status != "already_present" || result.RevisionID != first {
		t.Fatal(result)
	}
	var n int
	if err := e.db.DB().QueryRow("SELECT count(*) FROM change_log WHERE operation='revision_changed' AND origin='import' AND channel='mcp_stdio' AND edition_id=?", dest["edition_id"]).Scan(&n); err != nil || n != 1 {
		t.Fatal(err, n)
	}
	t.Log("changed bytes rejected and retained, fresh choice published one revision, retry already present")
}

func TestMCPInboxDestination(t *testing.T) {
	e, path, dest := staged(t)
	w := seedWork(t, e.db, store.TitleInput{Text: "Other", Kind: domain.TitleOriginal, Provenance: "manual"})
	if !e.call("bind_library_source", inboxArgs{"work_id": w, "edition_id": dest["edition_id"], "provider": "local", "source_id": "one", "language": "ja", "title": "Wrong", "confirm": true}).IsError {
		t.Fatal("mixed target")
	}
	bindInbox(t, e, dest)
	for _, bad := range []inboxArgs{{"name": "../Test"}, {"name": "Test", "entry_handle": "other"}, {"name": "Test", "provider": "local"}, {"name": "Test", "work_id": w, "edition_id": dest["edition_id"], "provider": "local", "source_id": "one"}} {
		if !e.call("preview_inbox", bad).IsError {
			t.Fatal("accepted", bad)
		}
	}
	dest["name"] = "Test"
	var summary stagedReview
	inventoryDecode(t, e.call("preview_inbox", dest), &summary)
	req := inboxArgs{"choice": summary.Choice, "confirm": true}
	if _, err := e.db.DB().Exec(`CREATE TRIGGER stage_race AFTER UPDATE OF current_revision ON content_sources
 BEGIN UPDATE editions SET revision=revision+1 WHERE id=NEW.edition_id; END`); err != nil {
		t.Fatal(err)
	}
	if !e.call("import_inbox", req).IsError {
		t.Fatal("changed target committed")
	}
	var n int
	if err := e.db.DB().QueryRow("SELECT count(*) FROM content_revisions").Scan(&n); err != nil || n != 0 {
		t.Fatal(n, err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	if _, err := e.db.DB().Exec("DROP TRIGGER stage_race"); err != nil {
		t.Fatal(err)
	}
	var out importStatus
	inventoryDecode(t, e.call("import_inbox", req), &out)
	if out.Status != "imported" || out.BookPath != "/editions/"+out.EditionID || out.EditionID != dest["edition_id"] {
		t.Fatal(out)
	}
	t.Log("wrong work and conflicting mid-commit edit rejected, zero revisions, one on retry")
}

func TestMCPInboxDuplicates(t *testing.T) {
	e, _, dest := staged(t)
	bindInbox(t, e, dest)
	write := func(name string) {
		if err := os.WriteFile(filepath.Join(e.root, "inbox", name), []byte("Story\nchapter"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("a.txt")
	write("b.txt")
	dest["name"] = "a.txt"
	var v stagedReview
	inventoryDecode(t, e.call("preview_inbox", dest), &v)
	if len(v.Duplicates) == 0 || v.Language == "" || v.Choice == "" {
		t.Fatal(v)
	}
	req := inboxArgs{"choice": v.Choice, "confirm": true}
	if !e.call("import_inbox", req).IsError {
		t.Fatal("missing consent")
	}
	req["override_duplicates"] = true
	write("c.txt")
	if !e.call("import_inbox", req).IsError {
		t.Fatal("changed duplicates")
	}
	inventoryDecode(t, e.call("preview_inbox", dest), &v)
	req["choice"] = v.Choice
	var out importStatus
	inventoryDecode(t, e.call("import_inbox", req), &out)
	if out.Status != "imported" {
		t.Fatal(out)
	}
}

func TestMCPInboxChoiceLifetime(t *testing.T) {
	var cache inboxChoices
	k := cache.add(stagedChoice{actor: "first", expires: time.Now().Add(time.Minute).Unix()})
	if _, ok := cache.get("second", k); ok {
		t.Fatal("wrong actor")
	}
	k = cache.add(stagedChoice{actor: "first", expires: time.Now().Add(-time.Minute).Unix()})
	if _, ok := cache.get("first", k); ok {
		t.Fatal("expired")
	}
	for range 140 {
		cache.add(stagedChoice{expires: time.Now().Add(time.Minute).Unix()})
	}
	if len(cache.entries) != 128 {
		t.Fatal(len(cache.entries))
	}
}
