//go:build linux

package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/HaidaDaniel/media-core/internal/library"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func TestRestoreStagePair(t *testing.T) {
	state, root, dest := initLibState(t), t.TempDir(), t.TempDir()
	rev := seedCLILibrary(t, state, root)
	code, out, stderr := runCLI(t, "backup", "create", "--state-dir", state, "--with-library", "--library-root", root, "--dest", dest, "--name", "pair")
	if code != ExitOK {
		t.Fatalf("backup: %d %s %s", code, out, stderr)
	}
	archive := backupDataFrom(t, out).Archive
	target := filepath.Join(t.TempDir(), "recovered")
	t.Setenv("MEDIA_CORE_STATE_DIR", state)
	t.Setenv("MEDIA_CORE_LIBRARY_ROOT", root)
	args := []string{"restore", archive, "--stage-pair", target}
	for _, bad := range [][]string{{"--force"}, {"--state-dir", state}, {"--stage-pair", root}} {
		if code, _, _ := runCLI(t, append(args, bad...)...); code != ExitUsage {
			t.Fatalf("accepted unsafe options %q: %d", bad, code)
		}
	}
	for _, name := range []string{state, root} {
		if err := os.Rename(name, name+".offline"); err != nil {
			t.Fatal(err)
		}
	}
	code, out, stderr = runCLI(t, args...)
	if code != ExitOK {
		t.Fatalf("restore: %d %s %s", code, out, stderr)
	}
	env := libEnv(t, out)
	raw, err := json.Marshal(env.Data)
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		State    string `json:"state_dir"`
		Library  string `json:"library_root"`
		Status   string `json:"status"`
		Dispatch *bool  `json:"dispatch_started"`
	}
	if err := json.Unmarshal(raw, &result); err != nil || !env.OK || result.Status != "staged" || result.Dispatch == nil || *result.Dispatch ||
		result.State != filepath.Join(target, "state") || result.Library != filepath.Join(target, "library") {
		t.Fatalf("response: %s %v", out, err)
	}
	if code, out, _ := runCLI(t, args...); code != ExitConflict || libEnv(t, out).Error.Code != "conflict" {
		t.Fatalf("second restore: %d %s", code, out)
	}
	db, err := store.Open(result.State)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	lib, err := library.New(db.DB(), result.Library)
	if err != nil {
		t.Fatal(err)
	}
	body, _, err := lib.ReadChapter(t.Context(), "narou", "ncli01ab", rev, 1)
	if err != nil || string(body) != "orig" {
		t.Fatalf("read: %s %v", body, err)
	}
	for _, name := range []string{state, root} {
		if _, err := os.Stat(name); !os.IsNotExist(err) {
			t.Fatalf("used configured live path %q", name)
		}
	}
}
