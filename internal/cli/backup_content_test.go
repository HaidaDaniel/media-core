package cli

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func TestBackupPairedLibrary(t *testing.T) {
	ctx := t.Context()
	state, root, dest := initLibState(t), t.TempDir(), t.TempDir()
	first := seedCLILibrary(t, state, root)
	db, err := store.Open(state)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	lib, err := library.New(db.DB(), root)
	if err != nil {
		t.Fatal(err)
	}
	second, err := lib.PublishRevision(ctx, library.PublishRequest{
		Provider: "narou", SourceID: "ncli01ab", Language: "ja", Title: "CLI Manual",
		Chapters: []library.InputChapter{{Number: 1, Text: []byte("new")}},
	})
	if err != nil {
		t.Fatal(err)
	}
	v, err := lib.CreateTranslationVersion(ctx, library.CreateTranslationRequest{EditionID: "e1", Language: "ru", SourceRevision: second.RevisionID})
	if err != nil {
		t.Fatal(err)
	}
	sha := func(s string) string { return library.SHA256([]byte(s)) }
	for _, body := range []string{"draft", "правка"} {
		if _, err := lib.PutTranslationChapter(ctx, v.ID, 1, []byte(body), sha("new")); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	for path, body := range map[string]string{
		filepath.Join(root, "inbox", "manual.txt"): "inbox",
		filepath.Join(state, "private.env"):        "private",
		filepath.Join(root, "staging", "pending"):  "pending",
	} {
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	args := []string{"backup", "create", "--state-dir", state, "--dest", dest, "--name", "pair", "--with-library", "--library-root", root}
	pair := filepath.Join(dest, "pair")
	blob := func(body string) string { h := sha(body); return filepath.Join("blobs", h[:2], h) }
	for _, body := range []string{"orig", "правка"} {
		path := filepath.Join(root, blob(body))
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		code, out, stderr := runCLI(t, args...)
		if code == ExitOK || code == ExitUsage || libEnv(t, out).OK {
			t.Fatalf("missing blob: %d %s %s", code, out, stderr)
		}
		if _, err := os.Stat(pair); !os.IsNotExist(err) {
			t.Fatalf("published broken pair: %v", err)
		}
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	code, out, stderr := runCLI(t, args...)
	if code != ExitOK {
		t.Fatalf("retry: %d %s %s", code, out, stderr)
	}
	data := backupDataFrom(t, out)
	if data.Archive != pair || data.Format != "media-core-snapshot-v3" {
		t.Fatalf("response %+v", data)
	}
	raw, err := os.ReadFile(filepath.Join(pair, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest struct {
		Library struct {
			Files []struct {
				Name, SHA256 string
				Size         int64
			}
		}
	}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, file := range manifest.Library.Files {
		b, err := os.ReadFile(filepath.Join(pair, "library", file.Name))
		if err != nil || int64(len(b)) != file.Size || sha(string(b)) != file.SHA256 {
			t.Fatalf("bad archive entry %q: %v", file.Name, err)
		}
		files[file.Name] = string(b)
	}
	for _, name := range []string{
		"sources/narou/ncli01ab/revisions/" + first + "/inventory.json",
		"sources/narou/ncli01ab/revisions/" + second.RevisionID + "/provenance.json",
		"translations/e1/" + v.ID + "/translation.json",
	} {
		if files[name] == "" {
			t.Fatalf("missing %s", name)
		}
	}
	for _, body := range []string{"orig", "new", "правка"} {
		if files[blob(body)] != body {
			t.Fatalf("lost %s", body)
		}
	}
	if files["inbox/manual.txt"] != "inbox" {
		t.Fatal("lost inbox")
	}
	for _, name := range []string{"private.env", "library/staging/pending"} {
		if _, err := os.Stat(filepath.Join(pair, name)); !os.IsNotExist(err) {
			t.Fatalf("unexpected %s: %v", name, err)
		}
	}
	snap, err := sql.Open("sqlite", "file:"+filepath.Join(pair, store.DBFileName)+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer snap.Close()
	var n int
	var hash string
	if err := snap.QueryRow("SELECT (SELECT count(*) FROM content_revisions), blob_sha256 FROM translation_chapters WHERE version_id=?", v.ID).Scan(&n, &hash); err != nil || n != 2 || hash != sha("правка") {
		t.Fatalf("snapshot references %d %q: %v", n, hash, err)
	}
}
