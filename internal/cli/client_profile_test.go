package cli

import (
	"strings"
	"testing"
)

func TestClientCommand(t *testing.T) {
	dir := initLibState(t)
	call := func(args ...string) map[string]any {
		t.Helper()
		code, out, errout := runCLI(t, append([]string{"mcp-client", "--state-dir", dir}, args...)...)
		if code != ExitOK || strings.Contains(errout, "mcp1_") {
			t.Fatalf("failed %s %d", args[0], code)
		}
		return libEnv(t, out).Data.(map[string]any)
	}
	a := call("issue", "--name", "demo")
	id := a["id"].(string)
	if a["profile"] != "full" || !strings.HasPrefix(a["key"].(string), "mcp1_") {
		t.Fatal("incorrect default")
	}
	b := call("rotate", id, "--name", "new")
	if b["id"] != id || b["key"] == a["key"] || b["name"] != "new" {
		t.Fatal("rotation changed identity or kept key")
	}
	if call("revoke", id)["key"] != nil {
		t.Fatal("revoke disclosed a token")
	}
	list := call("list")["clients"].([]any)
	row := list[0].(map[string]any)
	if len(list) != 1 || row["revoked_at"] == nil || row["key"] != nil || row["verifier"] != nil {
		t.Fatal("incorrect client listing")
	}
	for _, args := range [][]string{{"rotate", id}, {"issue", "--name", "demo", "--profile", "invalid"}, {"issue", "--name", "demo", "--expires-at", "2000-01-01T00:00:00Z"}} {
		code, out, errout := runCLI(t, append([]string{"mcp-client", "--state-dir", dir}, args...)...)
		if code == 0 || strings.Contains(out+errout, "mcp1_") {
			t.Fatalf("invalid command %s", args[0])
		}
	}
}
