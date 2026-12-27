package config

import (
	"strings"
	"testing"
)

func TestWatcherMCPConfig(t *testing.T) {
	for _, endpoint := range []string{"http://192.168.1.2/mcp", "http://token@127.0.0.1/mcp", "http://127.0.0.1:123/mcp?secret=x", "http://127.0.0.1:123/x", "file:///mcp", ""} {
		_, err := Resolve(Options{StateDir: t.TempDir(), Env: map[string]string{"MEDIA_CORE_WATCHER_ENDPOINT": endpoint, "MEDIA_CORE_WATCHER_TOKEN_FILE": "/private/watch"}})
		if err == nil || strings.Contains(err.Error(), "secret=x") {
			t.Fatalf("unsafe watcher config %q: %v", endpoint, err)
		}
	}
}

func TestWatcherMCPOptIn(t *testing.T) {
	for _, endpoint := range []string{"http://127.0.0.1:9000/mcp", "http://[::1]/mcp", "https://watcher.test/mcp"} {
		cfg, err := Resolve(Options{StateDir: t.TempDir(), Env: map[string]string{"MEDIA_CORE_WATCHER_ENDPOINT": endpoint, "MEDIA_CORE_WATCHER_TOKEN_FILE": "/private/watch"}})
		if err != nil || cfg.Watcher.Endpoint != endpoint || cfg.Watcher.TokenFile != "/private/watch" {
			t.Fatal("watcher settings not resolved", err)
		}
	}
}
