package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// isolatedEnv returns a test environment whose HOME points at a fresh
// temporary directory so defaults never touch the real user state.
func isolatedEnv(t *testing.T, vars map[string]string) map[string]string {
	t.Helper()
	env := map[string]string{"HOME": t.TempDir()}
	for k, v := range vars {
		env[k] = v
	}
	return env
}

func mustResolve(t *testing.T, opts Options) *Config {
	t.Helper()
	cfg, err := Resolve(opts)
	if err != nil {
		t.Fatalf("Resolve(%+v) error: %v", opts, err)
	}
	return cfg
}

func TestFlagOverridesEnvAndDefault(t *testing.T) {
	flag := filepath.Join(t.TempDir(), "explicit")
	envState := filepath.Join(t.TempDir(), "env")
	env := isolatedEnv(t, map[string]string{"MEDIA_CORE_STATE_DIR": envState})

	if cfg := mustResolve(t, Options{StateDir: flag, Env: env}); cfg.StateDir != flag {
		t.Errorf("flag precedence: StateDir = %q, want %q", cfg.StateDir, flag)
	}
	if cfg := mustResolve(t, Options{Env: env}); cfg.StateDir != envState {
		t.Errorf("env precedence: StateDir = %q, want %q", cfg.StateDir, envState)
	}
}

func TestXDGDefault(t *testing.T) {
	xdg := filepath.Join(t.TempDir(), "xdg")
	cfg := mustResolve(t, Options{Env: isolatedEnv(t, map[string]string{"XDG_DATA_HOME": xdg})})
	if want := filepath.Join(xdg, "media-core"); cfg.StateDir != want {
		t.Errorf("XDG default: StateDir = %q, want %q", cfg.StateDir, want)
	}
}

func TestRelativeXDGDefaultResolvesAgainstHome(t *testing.T) {
	home := t.TempDir()
	cfg := mustResolve(t, Options{Env: map[string]string{"HOME": home, "XDG_DATA_HOME": "rel/data"}})
	if want := filepath.Join(home, "rel", "data", "media-core"); cfg.StateDir != want {
		t.Errorf("relative XDG default: StateDir = %q, want %q", cfg.StateDir, want)
	}
}

func TestHomeDefault(t *testing.T) {
	home := t.TempDir()
	cfg := mustResolve(t, Options{Env: map[string]string{"HOME": home}})
	if want := filepath.Join(home, ".local", "share", "media-core"); cfg.StateDir != want {
		t.Errorf("HOME default: StateDir = %q, want %q", cfg.StateDir, want)
	}
}

func TestNoHomeNoXDGRejected(t *testing.T) {
	if _, err := Resolve(Options{Env: map[string]string{}}); err == nil {
		t.Error("Resolve with no HOME/XDG/flag: want error, got nil")
	}
}

func TestRelativeStateDirRejected(t *testing.T) {
	_, err := Resolve(Options{StateDir: "relative/state", Env: isolatedEnv(t, nil)})
	if err == nil || !strings.Contains(err.Error(), "absolute") {
		t.Errorf("relative state dir: err = %v, want absolute-path rejection", err)
	}
}

func TestSymlinkedStateDirRejected(t *testing.T) {
	real := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("cannot create symlink: %v", err)
	}
	if _, err := Resolve(Options{StateDir: link, Env: isolatedEnv(t, nil)}); err == nil || !strings.Contains(err.Error(), "symlink") {
		t.Errorf("symlinked state dir: err = %v, want symlink rejection", err)
	}
}

func TestStateDirNotADirectoryRejected(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}
	if _, err := Resolve(Options{StateDir: file, Env: isolatedEnv(t, nil)}); err == nil || !strings.Contains(err.Error(), "not a directory") {
		t.Errorf("file state dir: err = %v, want not-a-directory rejection", err)
	}
}

func TestResolveCreatesNoState(t *testing.T) {
	target := filepath.Join(t.TempDir(), "missing", "nested")
	mustResolve(t, Options{StateDir: target, Env: isolatedEnv(t, nil)})
	if _, err := os.Lstat(target); !os.IsNotExist(err) {
		t.Errorf("Resolve created %q; want no side effects", target)
	}
}

func TestExistingRealStateDirAccepted(t *testing.T) {
	dir := t.TempDir()
	cfg := mustResolve(t, Options{StateDir: dir, Env: isolatedEnv(t, nil)})
	if want, _ := filepath.Abs(dir); cfg.StateDir != want {
		t.Errorf("StateDir = %q, want canonical %q", cfg.StateDir, want)
	}
}

func TestDefaultIsNeverCheckoutRelative(t *testing.T) {
	home := t.TempDir()
	checkout := t.TempDir()
	if err := os.Chdir(checkout); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	cfg := mustResolve(t, Options{Env: map[string]string{"HOME": home}})
	if !strings.HasPrefix(cfg.StateDir, home) {
		t.Errorf("default StateDir = %q, want it under HOME %q, not the checkout %q", cfg.StateDir, home, checkout)
	}
}

func TestListenerDefaultIsLoopback(t *testing.T) {
	cfg := mustResolve(t, Options{Env: isolatedEnv(t, nil)})
	if cfg.ListenAddr != DefaultListenAddr {
		t.Errorf("default listener = %q, want %q", cfg.ListenAddr, DefaultListenAddr)
	}
}

func TestListenerFlagOverride(t *testing.T) {
	cfg := mustResolve(t, Options{ListenAddr: "127.0.0.1:9000", Env: isolatedEnv(t, nil)})
	if cfg.ListenAddr != "127.0.0.1:9000" {
		t.Errorf("listener = %q, want 127.0.0.1:9000", cfg.ListenAddr)
	}
}

func TestListenerInvalid(t *testing.T) {
	for _, addr := range []string{"127.0.0.1", "127.0.0.1:0", "127.0.0.1:65536", "127.0.0.1:notaport", ":8787"} {
		if _, err := Resolve(Options{ListenAddr: addr, Env: isolatedEnv(t, nil)}); err == nil {
			t.Errorf("listener %q: want error, got nil", addr)
		}
	}
}

func TestNonLoopbackRequiresExplicitRemoteTrio(t *testing.T) {
	base := Options{ListenAddr: "192.168.0.94:8787", Env: isolatedEnv(t, nil)}

	if _, err := Resolve(base); err == nil || !strings.Contains(err.Error(), "allow-remote") {
		t.Errorf("non-loopback without allow-remote: err = %v, want allow-remote rejection", err)
	}
	base.AllowRemote = true
	if _, err := Resolve(base); err == nil || !strings.Contains(err.Error(), "public origin") {
		t.Errorf("non-loopback without origin: err = %v, want public origin rejection", err)
	}
	base.PublicOrigin = "https://media.example.org"
	if _, err := Resolve(base); err == nil || !strings.Contains(err.Error(), "TLS") {
		t.Errorf("non-loopback without TLS: err = %v, want TLS rejection", err)
	}
	base.TLSCertFile = "/tls/cert.pem"
	base.TLSKeyFile = "/tls/key.pem"
	cfg := mustResolve(t, base)
	if !cfg.AllowRemote || cfg.PublicOrigin != "https://media.example.org" {
		t.Errorf("complete trio: cfg = %+v, want remote values retained", cfg)
	}
}

func TestLoopbackNamesDoNotRequireTrio(t *testing.T) {
	for _, addr := range []string{"localhost:8787", "[::1]:8787", "127.5.5.5:8787"} {
		cfg := mustResolve(t, Options{ListenAddr: addr, Env: isolatedEnv(t, nil)})
		if cfg.AllowRemote {
			t.Errorf("listener %q: AllowRemote = true, want false", addr)
		}
	}
}

func TestPublicOriginValidation(t *testing.T) {
	for _, origin := range []string{"http://media.example.org", "https://", "https://user:pass@media.example.org", "not a url"} {
		if _, err := Resolve(Options{PublicOrigin: origin, Env: isolatedEnv(t, nil)}); err == nil {
			t.Errorf("public origin %q: want error, got nil", origin)
		}
	}
	cfg := mustResolve(t, Options{PublicOrigin: "https://media.example.org", Env: isolatedEnv(t, nil)})
	if cfg.PublicOrigin != "https://media.example.org" {
		t.Errorf("public origin = %q, want it retained", cfg.PublicOrigin)
	}
}

func TestDiagnosticsRedactSecret(t *testing.T) {
	cfg := mustResolve(t, Options{Env: isolatedEnv(t, nil)})
	cfg.OwnerSecret = Secret("hunter2-super-secret-value")
	d := cfg.Diagnostics()
	if strings.Contains(d, "hunter2-super-secret-value") {
		t.Errorf("Diagnostics() %q exposes the owner secret", d)
	}
	if !strings.Contains(d, "ownerSecret=redacted") {
		t.Errorf("Diagnostics() %q does not show redacted secret", d)
	}
}

func TestDiagnosticsUnsetSecret(t *testing.T) {
	cfg := mustResolve(t, Options{Env: isolatedEnv(t, nil)})
	d := cfg.Diagnostics()
	if !strings.Contains(d, "ownerSecret=<unset>") {
		t.Errorf("Diagnostics() %q does not show unset secret", d)
	}
	if !strings.Contains(d, "stateDir="+cfg.StateDir) || !strings.Contains(d, "listen="+cfg.ListenAddr) {
		t.Errorf("Diagnostics() %q does not show state dir and listener", d)
	}
}

func TestTrustedLANIsExplicit(t *testing.T) {
	cfg := mustResolve(t, Options{Env: isolatedEnv(t, nil)})
	if cfg.TrustedLAN || cfg.LANHost != "" {
		t.Errorf("default = trustedLan %t lanHost %q, want false and empty", cfg.TrustedLAN, cfg.LANHost)
	}

	// A private IP alone does not infer LAN mode: the remote trio is still
	// required for a non-loopback listener.
	if _, err := Resolve(Options{ListenAddr: "192.168.1.100:8787", Env: isolatedEnv(t, nil)}); err == nil {
		t.Fatal("private IP without trusted LAN or remote trio: want error")
	}

	lan := mustResolve(t, Options{
		TrustedLAN: true,
		ListenAddr: "192.168.1.100:8787",
		LANHost:    "media.home.arpa",
		Env:        isolatedEnv(t, nil),
	})
	if !lan.TrustedLAN || lan.LANHost != "media.home.arpa" || lan.ListenAddr != "192.168.1.100:8787" {
		t.Errorf("trusted LAN config = %+v, want explicit mode, host and listener", lan)
	}
	if lan.AllowRemote || lan.PublicOrigin != "" || lan.TLSCertFile != "" || lan.TLSKeyFile != "" {
		t.Errorf("trusted LAN config borrowed remote HTTPS settings: %+v", lan)
	}
	if d := lan.Diagnostics(); !strings.Contains(d, "trustedLan=true") || !strings.Contains(d, "lanHost=media.home.arpa") {
		t.Errorf("Diagnostics() %q must show trusted LAN mode and host", d)
	}
}

func TestTrustedLANPrivateIPv4(t *testing.T) {
	for _, addr := range []string{"10.0.0.1:8787", "10.255.255.254:8787", "172.16.0.1:8787", "172.31.255.254:8787", "192.168.0.1:8787", "192.168.255.254:8787"} {
		cfg := mustResolve(t, Options{TrustedLAN: true, ListenAddr: addr, LANHost: "media.home.arpa", Env: isolatedEnv(t, nil)})
		if cfg.ListenAddr != addr {
			t.Errorf("listen %q: resolved to %q", addr, cfg.ListenAddr)
		}
	}
}

func TestTrustedLANRejectsUnsafeListeners(t *testing.T) {
	cases := map[string]string{
		"wildcard v4":      "0.0.0.0:8787",
		"wildcard v6":      "[::]:8787",
		"empty host":       ":8787",
		"public v4":        "8.8.8.8:8787",
		"just outside 172": "172.32.0.1:8787",
		"just outside 192": "192.169.0.1:8787",
		"link local":       "169.254.1.1:8787",
		"multicast v4":     "224.0.0.1:8787",
		"multicast v6":     "[ff02::1]:8787",
		"loopback v4":      "127.0.0.1:8787",
		"loopback v6":      "[::1]:8787",
		"hostname":         "media.home.arpa:8787",
		"mapped ipv4":      "[::ffff:192.168.1.10]:8787",
		"public ipv6":      "[2001:db8::1]:8787",
		"port zero":        "192.168.1.100:0",
		"no port":          "192.168.1.100",
	}
	for name, addr := range cases {
		_, err := Resolve(Options{TrustedLAN: true, ListenAddr: addr, LANHost: "media.home.arpa", Env: isolatedEnv(t, nil)})
		if err == nil {
			t.Errorf("%s (%q): want error, got nil", name, addr)
		}
		switch name {
		case "port zero", "no port", "empty host":
			// Malformed listener syntax is rejected during generic listener
			// resolution before LAN-specific validation runs.
		default:
			if !strings.Contains(err.Error(), "trusted LAN listen") {
				t.Errorf("%s (%q): error %q does not name the trusted LAN listener", name, addr, err)
			}
		}
	}
}

func TestTrustedLANIPv6ULA(t *testing.T) {
	for _, addr := range []string{"[fc00::1]:8787", "[fd12:3456::abcd]:8787", "[fdff:ffff:ffff:ffff:ffff:ffff:ffff:ffff]:8787"} {
		cfg := mustResolve(t, Options{TrustedLAN: true, ListenAddr: addr, Env: isolatedEnv(t, nil)})
		if !cfg.TrustedLAN {
			t.Errorf("ULA %q: mode not retained", addr)
		}
	}
	if _, err := Resolve(Options{TrustedLAN: true, ListenAddr: "[fe80::1]:8787", Env: isolatedEnv(t, nil)}); err == nil {
		t.Fatal("link-local IPv6: want error")
	}
}

func TestTrustedLANRequiresSuitableListen(t *testing.T) {
	_, err := Resolve(Options{TrustedLAN: true, LANHost: "media.home.arpa", Env: isolatedEnv(t, nil)})
	if err == nil || !strings.Contains(err.Error(), "trusted LAN listen") {
		t.Errorf("trusted LAN without --listen: err = %v, want listener guidance", err)
	}
}

func TestTrustedLANRejectsRemoteHTTPSCombination(t *testing.T) {
	combinations := []Options{
		{TrustedLAN: true, ListenAddr: "192.168.1.100:8787", AllowRemote: true, Env: isolatedEnv(t, nil)},
		{TrustedLAN: true, ListenAddr: "192.168.1.100:8787", PublicOrigin: "https://media.example.org", Env: isolatedEnv(t, nil)},
		{TrustedLAN: true, ListenAddr: "192.168.1.100:8787", TLSCertFile: "/tls/cert.pem", TLSKeyFile: "/tls/key.pem", Env: isolatedEnv(t, nil)},
	}
	for i, opts := range combinations {
		if _, err := Resolve(opts); err == nil || !strings.Contains(err.Error(), "trusted LAN cannot be combined") {
			t.Errorf("combination %d: err = %v, want explicit conflict", i, err)
		}
	}
}

func TestLANHostValidation(t *testing.T) {
	for _, host := range []string{"media.home.arpa", "inventory.home.arpa", "a.b", "x1.y-2.arpa"} {
		cfg := mustResolve(t, Options{TrustedLAN: true, ListenAddr: "192.168.1.100:8787", LANHost: host, Env: isolatedEnv(t, nil)})
		if cfg.LANHost != host {
			t.Errorf("lan host %q: resolved to %q", host, cfg.LANHost)
		}
	}
	for _, host := range []string{
		"http://media.home.arpa", "media.home.arpa:8787", "media.home.arpa/path",
		"media.home.arpa?x=1", "*.home.arpa", "a..b", "-media.home.arpa",
		"media-.home.arpa", "media.home.arpa.", "media_local.home.arpa",
		"192.168.1.100", "Media.home.arpa", "media.local", "singlelabel",
	} {
		_, err := Resolve(Options{TrustedLAN: true, ListenAddr: "192.168.1.100:8787", LANHost: host, Env: isolatedEnv(t, nil)})
		if err == nil {
			t.Errorf("lan host %q: want error, got nil", host)
		}
	}
	_, err := Resolve(Options{LANHost: "media.home.arpa", Env: isolatedEnv(t, nil)})
	if err == nil || !strings.Contains(err.Error(), "requires --trusted-lan") {
		t.Errorf("lan host without trusted LAN: err = %v", err)
	}
}

func TestPublicHTTPSBehaviorUnchanged(t *testing.T) {
	cfg := mustResolve(t, Options{
		ListenAddr:   "0.0.0.0:8787",
		AllowRemote:  true,
		PublicOrigin: "https://media.example.org",
		TLSCertFile:  "/tls/cert.pem",
		TLSKeyFile:   "/tls/key.pem",
		Env:          isolatedEnv(t, nil),
	})
	if cfg.TrustedLAN || cfg.LANHost != "" {
		t.Errorf("remote HTTPS config = trustedLan %t lanHost %q, want off", cfg.TrustedLAN, cfg.LANHost)
	}
	if _, err := Resolve(Options{TrustedLAN: true, ListenAddr: "192.168.1.100:8787", LANHost: "media.home.arpa", PublicOrigin: "http://media.home.arpa", Env: isolatedEnv(t, nil)}); err == nil {
		t.Fatal("trusted LAN with http public origin: want error")
	}
}

func TestArtworkDiscoveryDefaultAndOptOut(t *testing.T) {
	dir := t.TempDir()
	cfg := mustResolve(t, Options{StateDir: dir, Env: isolatedEnv(t, nil)})
	if !cfg.Artwork {
		t.Fatal("artwork discovery must be enabled by default without background work")
	}
	env := isolatedEnv(t, map[string]string{"MEDIA_CORE_ARTWORK": "false"})
	cfg = mustResolve(t, Options{StateDir: dir, Env: env})
	if cfg.Artwork {
		t.Fatal("MEDIA_CORE_ARTWORK=false must disable artwork routes")
	}
	cfg = mustResolve(t, Options{StateDir: dir, Artwork: false, ArtworkSet: true, Env: isolatedEnv(t, nil)})
	if cfg.Artwork {
		t.Fatal("--no-artwork must disable artwork routes")
	}
	cfg = mustResolve(t, Options{StateDir: dir, Artwork: true, ArtworkSet: true, Env: isolatedEnv(t, map[string]string{"MEDIA_CORE_ARTWORK": "false"})})
	if !cfg.Artwork {
		t.Fatal("an explicit flag must override MEDIA_CORE_ARTWORK")
	}
	env = isolatedEnv(t, map[string]string{"MEDIA_CORE_ARTWORK": "sometimes"})
	if _, err := Resolve(Options{StateDir: dir, Env: env}); err == nil {
		t.Fatal("invalid MEDIA_CORE_ARTWORK value must fail")
	}
}

func TestLibraryRootResolution(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "library")
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	cfg, err := Resolve(Options{LibraryRoot: root, Env: isolatedEnv(t, nil)})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if cfg.LibraryRoot != root {
		t.Fatalf("library root = %q, want %q", cfg.LibraryRoot, root)
	}
	if _, err := Resolve(Options{LibraryRoot: "relative/library", Env: isolatedEnv(t, nil)}); err == nil {
		t.Fatal("expected relative library root rejection")
	}
	link := filepath.Join(base, "link")
	if err := os.Symlink(root, link); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	if _, err := Resolve(Options{LibraryRoot: link, Env: isolatedEnv(t, nil)}); err == nil {
		t.Fatal("expected symlinked library root rejection")
	}
}

func TestLibraryRootMustDifferFromStateDir(t *testing.T) {
	base := t.TempDir()
	state := filepath.Join(base, "state")
	if err := os.MkdirAll(state, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if _, err := Resolve(Options{StateDir: state, LibraryRoot: state, Env: isolatedEnv(t, nil)}); err == nil {
		t.Fatal("expected state/library overlap rejection")
	}
}

func TestAcquireTickConfig(t *testing.T) {
	state := t.TempDir()
	source := filepath.Join(t.TempDir(), "events.json")
	if err := os.WriteFile(source, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	env := isolatedEnv(t, map[string]string{
		"MEDIA_CORE_ACQUIRE_TICK_INTERVAL": "15m",
		"MEDIA_CORE_ACQUIRE_SYNC_SOURCE":   source,
	})
	cfg := mustResolve(t, Options{StateDir: state, Env: env})
	if cfg.AcquireTickInterval.String() != "15m0s" {
		t.Fatalf("interval = %s", cfg.AcquireTickInterval)
	}
	if cfg.AcquireSyncSource != source {
		t.Fatalf("source = %q", cfg.AcquireSyncSource)
	}
	wantCursor := filepath.Join(state, "acquire-cursor.json")
	if cfg.AcquireCursor != wantCursor {
		t.Fatalf("cursor = %q, want %q", cfg.AcquireCursor, wantCursor)
	}
}

func TestAcquireTickDisabledByDefault(t *testing.T) {
	cfg := mustResolve(t, Options{Env: isolatedEnv(t, nil)})
	if cfg.AcquireTickInterval != 0 || cfg.AcquireSyncSource != "" {
		t.Fatalf("tick must be disabled by default: %+v", cfg)
	}
}

func TestAcquireTickRejectsInvalidValues(t *testing.T) {
	state := t.TempDir()
	cases := []map[string]string{
		{"MEDIA_CORE_ACQUIRE_TICK_INTERVAL": "10s", "MEDIA_CORE_ACQUIRE_SYNC_SOURCE": "x"},
		{"MEDIA_CORE_ACQUIRE_TICK_INTERVAL": "15m", "MEDIA_CORE_ACQUIRE_SYNC_SOURCE": "relative.json"},
		{"MEDIA_CORE_ACQUIRE_TICK_INTERVAL": "15m"},
	}
	for _, vars := range cases {
		env := isolatedEnv(t, vars)
		if _, err := Resolve(Options{StateDir: state, Env: env}); err == nil {
			t.Fatalf("expected rejection for %v", vars)
		}
	}
}

func TestAcquireCursorMustBeInsideState(t *testing.T) {
	state := t.TempDir()
	source := filepath.Join(t.TempDir(), "events.json")
	if err := os.WriteFile(source, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	env := isolatedEnv(t, map[string]string{
		"MEDIA_CORE_ACQUIRE_TICK_INTERVAL": "15m",
		"MEDIA_CORE_ACQUIRE_SYNC_SOURCE":   source,
		"MEDIA_CORE_ACQUIRE_CURSOR":        filepath.Join(t.TempDir(), "outside.json"),
	})
	if _, err := Resolve(Options{StateDir: state, Env: env}); err == nil {
		t.Fatal("cursor outside state dir must be rejected")
	}
}

func TestAcquireSyncCommandMustBeAbsoluteExecutable(t *testing.T) {
	state := t.TempDir()
	source := filepath.Join(t.TempDir(), "events.json")
	if err := os.WriteFile(source, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	command := filepath.Join(t.TempDir(), "release-watcher")
	if err := os.WriteFile(command, []byte("#!/bin/sh\n"), 0700); err != nil {
		t.Fatal(err)
	}
	env := isolatedEnv(t, map[string]string{
		"MEDIA_CORE_ACQUIRE_TICK_INTERVAL": "15m",
		"MEDIA_CORE_ACQUIRE_SYNC_COMMAND":  command,
	})
	cfg := mustResolve(t, Options{StateDir: state, Env: env})
	if cfg.AcquireSyncCommand != command {
		t.Fatalf("command = %q", cfg.AcquireSyncCommand)
	}
	bad := isolatedEnv(t, map[string]string{
		"MEDIA_CORE_ACQUIRE_TICK_INTERVAL": "15m",
		"MEDIA_CORE_ACQUIRE_SYNC_COMMAND":  "release-watcher",
	})
	if _, err := Resolve(Options{StateDir: state, Env: bad}); err == nil {
		t.Fatal("relative command must be rejected")
	}
}

func TestAcquireTickMCPOptIn(t *testing.T) {
	fixture := filepath.Join(t.TempDir(), "other")
	if err := os.WriteFile(fixture, []byte("{}"), 0700); err != nil {
		t.Fatal(err)
	}
	state := t.TempDir()
	env := isolatedEnv(t, map[string]string{
		"MEDIA_CORE_ACQUIRE_TICK_INTERVAL": "15m", "MEDIA_CORE_ACQUIRE_SYNC_MCP": "1",
		"MEDIA_CORE_WATCHER_ENDPOINT": "http://127.0.0.1:21234/mcp", "MEDIA_CORE_WATCHER_TOKEN_FILE": "/private/watcher",
	})
	if cfg, err := Resolve(Options{StateDir: state, Env: env}); err != nil || !cfg.AcquireSyncMCP || cfg.AcquireCursor != "" {
		t.Fatalf("MCP-only tick: %v", err)
	}
	for k, v := range map[string]string{"MEDIA_CORE_ACQUIRE_SYNC_MCP": "auto", "MEDIA_CORE_ACQUIRE_SYNC_COMMAND": fixture, "MEDIA_CORE_ACQUIRE_SYNC_SOURCE": fixture, "MEDIA_CORE_ACQUIRE_TICK_INTERVAL": "", "MEDIA_CORE_WATCHER_ENDPOINT": ""} {
		old := env[k]
		env[k] = v
		if _, err := Resolve(Options{StateDir: state, Env: env}); err == nil {
			t.Errorf("accepted %s", k)
		}
		env[k] = old
	}
}
