package integration

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The browser qualification is a separate, explicit two-repository
// command. Missing inputs must never degrade into a passing fixture test.
func TestWatchQualificationRequiresCandidates(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("the opt-in shell harness requires Bash")
	}
	for _, tc := range []struct {
		args []string
		want string
	}{
		{nil, "usage:"},
		{[]string{filepath.Join(t.TempDir(), "absent"), strings.Repeat("a", 40), strings.Repeat("b", 40)}, "Release Watcher checkout required"},
		{[]string{t.TempDir(), "main", "master"}, "exact Media Core and Release Watcher SHAs required"},
	} {
		cmd := exec.CommandContext(t.Context(), bash, append([]string{"run-watch-qualification.sh"}, tc.args...)...)
		cmd.Env = append(os.Environ(), "QUALIFY_WATCHER_REPO=/unused")
		raw, err := cmd.CombinedOutput()
		if err == nil || !strings.Contains(string(raw), tc.want) {
			t.Errorf("expected failure containing %q, got %v %s", tc.want, err, raw)
		}
	}
}
