package acquisition

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/library"
)

// A configured program alone must never authorize a network request.
// This stub writes a marker instead of contacting anything.
func TestConfiguredDownloaderNeedsPermission(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "stub.sh")
	if err := os.WriteFile(script, []byte("echo called >>calls\nexit 1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	d := NewNarouDownloader("/bin/sh", script, 0)
	engine, lib, _ := newEngineTest(t, d)
	ctx := t.Context()
	seedSource(t, lib, "n1234a")
	job, err := lib.CreateDownloadJob(ctx, "narou", "n1234a", []int{1}, "owner")
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		_, err = engine.RunJob(ctx, job.ID)
		if !errors.Is(err, library.ErrNotReady) || !strings.Contains(err.Error(), "text permission") {
			t.Errorf("permission denial missing: %v", err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "calls")); !os.IsNotExist(err) {
		t.Error("invoked downloader without permission")
	}
	got, err := lib.GetDownloadJob(ctx, job.ID)
	if err != nil || got.Status != "queued" || got.Attempts != 0 {
		t.Errorf("denial spent attempts: %d %s %v", got.Attempts, got.Status, err)
	}
}

func TestNarouTextGrantIsExactPrivateAndRevocable(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "permission")
	allow := "narou text n1234a\n"
	d := NewNarouDownloader("/bin/sh", "unused", 0)
	d.TextGrants = path
	check := func(want bool) {
		t.Helper()
		if d.AllowsText("narou", "n1234a") != want || d.AllowsText("narou", "n1234") || d.AllowsText("other", "n1234a") || d.AllowsText("narou", "N1234A") {
			t.Fatalf("expected exact grant = %v", want)
		}
	}
	replace := func(data string, mode os.FileMode) {
		t.Helper()
		if err := os.WriteFile(path+".tmp", []byte(data), mode); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path+".tmp", mode); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(path+".tmp", path); err != nil {
			t.Fatal(err)
		}
	}
	check(false)
	for _, text := range []string{"", "narou text *\n", "narou catalog n1234a\n", "narou text n1234ab\n", allow + "bad", allow + strings.Repeat("\n", maxGrantBytes)} {
		replace(text, 0600)
		check(false)
	}
	replace(allow, 0644)
	check(false)
	replace(allow+"narou text n9999a", 0400)
	check(true)
	link := filepath.Join(dir, "link")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	d.TextGrants = link
	check(false)
	d.TextGrants = path
	replace("narou text n9999a", 0600)
	check(false)
	replace(allow, 0600)
	check(true)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	check(false)
}

type admittedFixture struct {
	*fakeDownloader
	grants *NarouDownloader
}

func (d *admittedFixture) AllowsText(provider, id string) bool {
	return d.grants.AllowsText(provider, id)
}

func TestNarouTextRevokedDuringDownload(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	path := filepath.Join(dir, "permission")
	d := &admittedFixture{&fakeDownloader{}, &NarouDownloader{TextGrants: path}}
	engine, lib, _ := newEngineTest(t, d)
	seedSource(t, lib, "n1234a")
	if err := lib.SetSourceURL(ctx, "narou", "n1234a", "https://ncode.syosetu.com/n9999a/"); err != nil {
		t.Fatal(err)
	}
	old := publishChapters(t, lib, "n1234a", map[int]string{1: "retained"})
	job, err := lib.CreateDownloadJob(ctx, "narou", "n1234a", []int{2}, "owner")
	if err != nil {
		t.Fatal(err)
	}
	grant := func() {
		t.Helper()
		if err := os.WriteFile(path, []byte("narou text n1234a\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	grant()
	d.before = func() {
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := engine.RunJob(ctx, job.ID); !errors.Is(err, ErrTextPermission) {
		t.Fatal(err)
	}
	if d.manifest.Source.URL != "https://ncode.syosetu.com/n1234a/1/" {
		t.Fatal("followed remote metadata", d.manifest.Source)
	}
	if src, err := lib.Source(ctx, "narou", "n1234a"); err != nil || src.CurrentRevision != old {
		t.Fatal("published after revocation", err)
	}
	reopened := New(lib, Config{Downloader: d})
	if _, err := reopened.RunJob(ctx, job.ID); !errors.Is(err, ErrTextPermission) || len(d.requested()) != 1 {
		t.Fatal("revocation failed", err)
	}
	grant()
	d.before = nil
	if r, err := reopened.RunJob(ctx, job.ID); err != nil || r.Job.Attempts != 2 || r.Revision == old {
		t.Fatal(r, err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := reopened.RunJob(ctx, job.ID); err != nil || len(d.requested()) != 2 {
		t.Fatal("completed replay spent an attempt", err)
	}
}

func TestNarouAdapterRejectsRepointedRequest(t *testing.T) {
	stage := t.TempDir()
	d := NewNarouDownloader("/bin/sh", filepath.Join(stage, "unused.sh"), 0)
	d.TextGrants = filepath.Join(stage, "admission")
	if err := os.WriteFile(d.TextGrants, []byte("narou text n1234a"), 0600); err != nil {
		t.Fatal(err)
	}
	_, err := d.Download(t.Context(), DownloadRequest{Provider: "narou", SourceID: "n1234a", SourceURL: "https://ncode.syosetu.com/n9999a/1/", OutputDir: stage}, stage)
	if !errors.Is(err, ErrTextPermission) {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(stage, "request.json")); !os.IsNotExist(err) {
		t.Fatal("wrote a redirected request")
	}
}
