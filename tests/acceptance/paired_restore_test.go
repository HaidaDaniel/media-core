//go:build linux

package acceptance

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/backup"
	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func TestStagePairWithoutOriginalDisk(t *testing.T) {
	ctx := t.Context()
	state, svc, db := openFreshService(t)
	ids := seedScenarioF(t, svc)
	root := t.TempDir()
	lib, err := library.New(db.DB(), root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lib.BindSource(ctx, "narou", "n1234a", ids.e3, "ja", "Example"); err != nil {
		t.Fatal(err)
	}
	publish := func(text string) string {
		t.Helper()
		rev, err := lib.PublishRevision(ctx, library.PublishRequest{Provider: "narou", SourceID: "n1234a", Language: "ja", Title: "Example", Chapters: []library.InputChapter{{Number: 1, Text: []byte(text)}}})
		if err != nil {
			t.Fatal(err)
		}
		return rev.RevisionID
	}
	old, current := publish("old"), publish("new")
	v, err := lib.CreateTranslationVersion(ctx, library.CreateTranslationRequest{EditionID: ids.e3, Language: "ru", SourceRevision: current})
	if err != nil {
		t.Fatal(err)
	}
	sourceHash := library.SHA256([]byte("new"))
	for _, text := range []string{"draft", "исправление"} {
		if _, err := lib.PutTranslationChapter(ctx, v.ID, 1, []byte(text), sourceHash); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	archive, err := app.CreatePairedBackup(ctx, state, root, app.BackupRequest{DestDir: t.TempDir(), Name: "pair"})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{state, root} {
		if err := os.Rename(name, name+".offline"); err != nil {
			t.Fatal(err)
		}
	}
	target := filepath.Join(t.TempDir(), "recovery")
	reject := func(reason string) {
		t.Helper()
		_, err := app.StagePair(ctx, archive.Archive, target)
		var e *app.AppError
		if !errors.As(err, &e) || e.Code != app.ErrInvalidArgument || !strings.Contains(err.Error(), reason) {
			t.Fatalf("expected rejection for %q: %v", reason, err)
		}
		if _, err := os.Lstat(target); !os.IsNotExist(err) {
			t.Fatalf("incomplete pair published: %v", err)
		}
	}
	for _, text := range []string{"old", "исправление"} {
		hash := library.SHA256([]byte(text))
		name := filepath.Join(archive.Archive, "library", "blobs", hash[:2], hash)
		if err := os.Remove(name); err != nil {
			t.Fatal(err)
		}
		reject("inventory")
		if err := os.WriteFile(name, []byte(strings.Repeat("x", len(text))), 0600); err != nil {
			t.Fatal(err)
		}
		reject("inventory")
		if err := os.WriteFile(name, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}

	// A mismatched current pointer must fail Reconcile even if its file
	// hash in the backup manifest also changed.
	manifest := filepath.Join(archive.Archive, backup.ManifestFileName)
	raw, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	var m backup.Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	rel := "sources/narou/n1234a/current"
	pointer := filepath.Join(archive.Archive, "library", rel)
	original, err := os.ReadFile(pointer)
	if err != nil {
		t.Fatal(err)
	}
	bad := []byte(old + "\n")
	for i, f := range m.Library.Files {
		if f.Name == rel {
			m.Library.Files[i].Size = int64(len(bad))
			m.Library.Files[i].SHA256 = library.SHA256(bad)
		}
	}
	modified, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	write := func(name string, b []byte) {
		t.Helper()
		if err := os.WriteFile(name, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(manifest, append(modified, '\n'))
	write(pointer, bad)
	reject("pointer_mismatch")
	write(manifest, raw)
	write(pointer, original)

	res, err := app.StagePair(ctx, archive.Archive, target)
	if err != nil || res.Status != "staged" || res.DispatchStarted || res.DB != archive.DB {
		t.Fatalf("restore: %+v %v", res, err)
	}
	dest, err := store.Open(res.StateDir)
	if err != nil {
		t.Fatal(err)
	}
	defer dest.Close()
	assertRestoredFixture(t, app.NewService(dest), ids, 5)
	restored, err := library.New(dest.DB(), res.LibraryRoot)
	if err != nil {
		t.Fatal(err)
	}
	src, err := restored.Source(ctx, "narou", "n1234a")
	if err != nil || src.CurrentRevision != current {
		t.Fatalf("current: %+v %v", src, err)
	}
	for rev, want := range map[string]string{old: "old", current: "new"} {
		data, _, err := restored.ReadChapter(ctx, "narou", "n1234a", rev, 1)
		if err != nil || string(data) != want {
			t.Fatalf("revision %s: %q %v", rev, data, err)
		}
	}
	body, ch, err := restored.ReadTranslationChapter(ctx, ids.e3, v.ID, 1)
	if err != nil || string(body) != "исправление" || ch.SourceSHA256 != sourceHash {
		t.Fatalf("edit: %q %+v %v", body, ch, err)
	}
	for _, name := range []string{state, root} {
		if _, err := os.Stat(name); !os.IsNotExist(err) {
			t.Fatalf("recreated original %q", name)
		}
	}
}
