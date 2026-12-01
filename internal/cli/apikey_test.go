package cli

import (
	"strings"
	"testing"
)

func TestAPIKeyCommandLifecycle(t *testing.T) {
	dir := initLibState(t)
	code, out, errw := runCLI(t, "api-key", "create", "--state-dir", dir, "--name", "translator", "--scope", "library:read,library:write")
	if code != ExitOK {
		t.Fatalf("create: exit = %d, stderr = %q", code, errw)
	}
	env := libEnv(t, out)
	data, ok := env.Data.(map[string]any)
	if !ok {
		t.Fatalf("create data = %T", env.Data)
	}
	key, _ := data["key"].(string)
	if !strings.HasPrefix(key, "mc_") {
		t.Fatalf("key = %q, want mc_ prefix", key)
	}
	id, _ := data["id"].(string)

	code, out, errw = runCLI(t, "api-key", "list", "--state-dir", dir)
	if code != ExitOK {
		t.Fatalf("list: exit = %d, stderr = %q", code, errw)
	}
	env = libEnv(t, out)
	list, _ := env.Data.(map[string]any)
	keys, _ := list["keys"].([]any)
	if len(keys) != 1 {
		t.Fatalf("keys = %v, want one", list["keys"])
	}
	if _, leaked := keys[0].(map[string]any)["key"]; leaked {
		t.Fatal("list leaked the raw bearer key")
	}

	code, out, errw = runCLI(t, "api-key", "revoke", id, "--state-dir", dir)
	if code != ExitOK {
		t.Fatalf("revoke: exit = %d, stderr = %q", code, errw)
	}
	env = libEnv(t, out)
	revoked, _ := env.Data.(map[string]any)
	if revoked["revoked_at"] == nil {
		t.Fatalf("revoked key has no instant: %v", revoked)
	}
}
