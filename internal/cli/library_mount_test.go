//go:build linux

package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestLibraryMountMissingAndRetry(t *testing.T) {
	state, volume := t.TempDir(), filepath.Join(t.TempDir(), "volume")
	root := filepath.Join(volume, "library")
	if code, _, errw := runCLI(t, "init", "--state-dir", state); code != ExitOK {
		t.Fatal(errw)
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	marker := strings.Repeat("a", 64)
	if err := os.WriteFile(filepath.Join(root, ".media-core-root"), []byte(marker+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var st syscall.Stat_t
	if err := syscall.Stat(root, &st); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MEDIA_CORE_LIBRARY_ROOT", root)
	t.Setenv("MEDIA_CORE_LIBRARY_EXPECTED_ROOT", root)
	t.Setenv("MEDIA_CORE_LIBRARY_IDENTITY", fmt.Sprintf("%d:%d:%s", st.Dev, st.Ino, marker))
	if err := os.Rename(volume, volume+".away"); err != nil {
		t.Fatal(err)
	}
	args := []string{"library", "reconcile", "--dry-run", "--state-dir", state, "--library-root", root}
	code, out, stderr := runCLI(t, args...)
	if _, err := os.Stat(volume); !os.IsNotExist(err) || code == ExitOK {
		t.Fatalf("missing volume recreated or accepted: %v, %d %s %s", err, code, out, stderr)
	}
	for _, cmd := range [][]string{
		{"mcp", "--state-dir", state},
		{"acquire", "run", "--state-dir", state, "--limit", "1"},
		{"backup", "create", "--state-dir", state, "--with-library", "--dest", filepath.Join(t.TempDir(), "archives")},
	} {
		code, out, stderr := runCLI(t, cmd...)
		if code == ExitOK || !strings.Contains(out+stderr, "configured storage unavailable") {
			t.Fatalf("%s: %d %s %s", cmd[0], code, out, stderr)
		}
		if _, err := os.Stat(volume); !os.IsNotExist(err) {
			t.Fatalf("%s recreated volume", cmd[0])
		}
	}
	if err := os.Rename(volume+".away", volume); err != nil {
		t.Fatal(err)
	}
	if code, out, errw := runCLI(t, args...); code != ExitOK {
		t.Fatalf("retry: %d %s %s", code, out, errw)
	}
	if _, err := os.Stat(filepath.Join(root, "staging")); err != nil {
		t.Fatal(err)
	}
}
