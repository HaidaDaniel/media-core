// Package config resolves explicit media-core configuration.
//
// Precedence: explicit flags override environment, which overrides
// defaults. Resolution is pure: it never creates state directories,
// binds listeners, or renders secret values.
package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// DefaultListenAddr is the loopback listener used when none is provided.
const DefaultListenAddr = "127.0.0.1:8787"

// Secret wraps a value that must never appear in diagnostics.
type Secret string

// String renders the secret for diagnostics without exposing the value.
func (s Secret) String() string {
	if s == "" {
		return "<unset>"
	}
	return "redacted"
}

// Options carries explicit (flag) values and, for tests, a fixed
// environment. A nil Env reads the real process environment.
type Options struct {
	StateDir              string
	ListenAddr            string
	PublicOrigin          string
	AllowRemote           bool
	TLSCertFile           string
	TLSKeyFile            string
	TrustedLAN            bool
	LANHost               string
	Artwork               bool
	ArtworkSet            bool
	LibraryRoot           string
	NarouDownloaderScript string
	NarouNodeBin          string
	AcquireTickInterval   string
	AcquireSyncSource     string
	AcquireSyncCommand    string
	AcquireCursor         string
	Env                   map[string]string
}

// lookup returns the environment value for key, preferring the test
// environment when present.
func (o Options) lookup(key string) string {
	if o.Env != nil {
		return o.Env[key]
	}
	return os.Getenv(key)
}

// Config is the resolved, validated configuration.
type Config struct {
	LibraryIdentity       string
	NarouTextGrants       string
	Watcher               WatcherMCP
	StateDir              string
	ListenAddr            string
	PublicOrigin          string
	AllowRemote           bool
	TLSCertFile           string
	TLSKeyFile            string
	TrustedLAN            bool
	LANHost               string
	Artwork               bool
	LibraryRoot           string
	NarouDownloaderScript string
	NarouNodeBin          string
	AcquireTickInterval   time.Duration
	AcquireSyncMCP        bool
	AcquireSyncSource     string
	AcquireSyncCommand    string
	AcquireCursor         string
	OwnerSecret           Secret
}

// Resolve computes the configuration from explicit values, the
// environment, and defaults. It performs no filesystem writes.
func Resolve(opts Options) (*Config, error) {
	cfg := &Config{
		AllowRemote: opts.AllowRemote,
		TLSCertFile: opts.TLSCertFile,
		TLSKeyFile:  opts.TLSKeyFile,
		TrustedLAN:  opts.TrustedLAN,
		LANHost:     strings.TrimSpace(opts.LANHost),
		Artwork:     true,
	}
	if opts.ArtworkSet {
		cfg.Artwork = opts.Artwork
	} else {
		artworkEnv, artworkSet := os.LookupEnv("MEDIA_CORE_ARTWORK")
		if opts.Env != nil {
			artworkEnv, artworkSet = opts.Env["MEDIA_CORE_ARTWORK"]
		}
		if artworkSet {
			switch v := strings.ToLower(strings.TrimSpace(artworkEnv)); v {
			case "", "1", "true", "on":
				cfg.Artwork = true
			case "0", "false", "off":
				cfg.Artwork = false
			default:
				return nil, fmt.Errorf("MEDIA_CORE_ARTWORK must be true or false, got %q", artworkEnv)
			}
		}
	}
	if err := cfg.resolveStateDir(opts.StateDir, opts.lookup); err != nil {
		return nil, err
	}
	if err := cfg.resolveLibraryRoot(opts.LibraryRoot, opts.lookup); err != nil {
		return nil, err
	}
	// No request, CLI flag or saved book policy can supply this admission.
	// Missing or revoked files disable downloads without disabling reading.
	cfg.NarouTextGrants = opts.lookup("MEDIA_CORE_NAROU_TEXT_GRANTS")
	if err := cfg.resolveNarouDownloader(opts.NarouDownloaderScript, opts.NarouNodeBin, opts.lookup); err != nil {
		return nil, err
	}
	cfg.Watcher = WatcherMCP{Endpoint: opts.lookup("MEDIA_CORE_WATCHER_ENDPOINT"), TokenFile: opts.lookup("MEDIA_CORE_WATCHER_TOKEN_FILE")}
	if err := cfg.Watcher.Validate(); err != nil {
		return nil, err
	}
	if err := cfg.resolveAcquireTick(opts, cfg.StateDir, opts.lookup); err != nil {
		return nil, err
	}
	if cfg.LibraryRoot != "" && pathsOverlap(cfg.LibraryRoot, cfg.StateDir) {
		return nil, fmt.Errorf("library root must not overlap the state directory")
	}
	if err := cfg.resolveListener(opts.ListenAddr); err != nil {
		return nil, err
	}
	if err := cfg.resolvePublicOrigin(opts.PublicOrigin); err != nil {
		return nil, err
	}
	if cfg.TrustedLAN {
		if err := cfg.validateTrustedLAN(); err != nil {
			return nil, err
		}
	} else {
		if cfg.LANHost != "" {
			return nil, fmt.Errorf("lan host %q requires --trusted-lan", cfg.LANHost)
		}
		if err := cfg.validateRemote(); err != nil {
			return nil, err
		}
	}
	return cfg, nil
}

// resolveStateDir applies flag > MEDIA_CORE_STATE_DIR > XDG_DATA_HOME >
// HOME precedence and validates the result.
func (c *Config) resolveStateDir(explicit string, lookup func(string) string) error {
	var raw string
	switch {
	case explicit != "":
		raw = explicit
	case lookup("MEDIA_CORE_STATE_DIR") != "":
		raw = lookup("MEDIA_CORE_STATE_DIR")
	default:
		raw = defaultStateDir(lookup)
	}
	if raw == "" {
		return fmt.Errorf("state dir: cannot resolve a default; set MEDIA_CORE_STATE_DIR, XDG_DATA_HOME or HOME")
	}
	if !filepath.IsAbs(raw) {
		return fmt.Errorf("state dir %q must be an absolute path", raw)
	}
	abs, err := filepath.Abs(raw)
	if err != nil {
		return fmt.Errorf("state dir: %w", err)
	}
	info, err := os.Lstat(abs)
	switch {
	case err == nil:
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("state dir %q is a symlink", abs)
		}
		if !info.IsDir() {
			return fmt.Errorf("state dir %q is not a directory", abs)
		}
	case !os.IsNotExist(err):
		return fmt.Errorf("state dir: %w", err)
	}
	c.StateDir = abs
	return nil
}

// pathsOverlap reports whether one path is equal to or an ancestor of the
// other, so the local database can never live under a network content root.
func pathsOverlap(a, b string) bool {
	if a == b {
		return true
	}
	return strings.HasPrefix(a, b+string(filepath.Separator)) || strings.HasPrefix(b, a+string(filepath.Separator))
}

// resolveLibraryRoot applies flag > MEDIA_CORE_LIBRARY_ROOT precedence. An
// empty value leaves the content library disabled, preserving existing
// catalog-only deployments. A configured root must be absolute and must not
// be a symlink.
func (c *Config) resolveLibraryRoot(explicit string, lookup func(string) string) error {
	raw := explicit
	if raw == "" {
		raw = lookup("MEDIA_CORE_LIBRARY_ROOT")
	}
	if raw == "" {
		return nil
	}
	if !filepath.IsAbs(raw) {
		return fmt.Errorf("library root %q must be an absolute path", raw)
	}
	abs, err := filepath.Abs(raw)
	if err != nil {
		return fmt.Errorf("library root: %w", err)
	}
	info, err := os.Lstat(abs)
	switch {
	case err == nil:
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("library root %q is a symlink", abs)
		}
		if !info.IsDir() {
			return fmt.Errorf("library root %q is not a directory", abs)
		}
	case !os.IsNotExist(err):
		return fmt.Errorf("library root: %w", err)
	}
	expected, identity := lookup("MEDIA_CORE_LIBRARY_EXPECTED_ROOT"), lookup("MEDIA_CORE_LIBRARY_IDENTITY")
	if expected != "" || identity != "" {
		if abs != expected || identity == "" {
			return fmt.Errorf("configured library requires a matching expected root and storage identity")
		}
		c.LibraryIdentity = identity
	}
	c.LibraryRoot = abs
	return nil
}

// resolveNarouDownloader resolves the local Narou downloader script and node
// executable. An unset script leaves acquisition disabled. A configured
// script must be an absolute, non-symlinked regular file; the node executable
// is either "node" (PATH lookup) or an absolute path.
func (c *Config) resolveNarouDownloader(explicitScript, explicitNode string, lookup func(string) string) error {
	script := strings.TrimSpace(explicitScript)
	if script == "" {
		script = strings.TrimSpace(lookup("MEDIA_CORE_NAROU_DOWNLOADER"))
	}
	node := strings.TrimSpace(explicitNode)
	if node == "" {
		node = strings.TrimSpace(lookup("MEDIA_CORE_NODE"))
	}
	if node == "" {
		node = "node"
	}
	if node != "node" && !filepath.IsAbs(node) {
		return fmt.Errorf("MEDIA_CORE_NODE %q must be \"node\" or an absolute path", node)
	}
	if script == "" {
		c.NarouNodeBin = node
		return nil
	}
	if !filepath.IsAbs(script) {
		return fmt.Errorf("MEDIA_CORE_NAROU_DOWNLOADER %q must be an absolute path", script)
	}
	abs, err := filepath.Abs(script)
	if err != nil {
		return fmt.Errorf("narou downloader: %w", err)
	}
	info, err := os.Lstat(abs)
	if err != nil {
		return fmt.Errorf("narou downloader %q: %w", abs, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("narou downloader %q must not be a symlink", abs)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("narou downloader %q is not a regular file", abs)
	}
	c.NarouDownloaderScript = abs
	c.NarouNodeBin = node
	return nil
}

// resolveAcquireTick configures the opt-in, non-resident acquire tick. An
// unset interval leaves the tick disabled. The sync source is either an
// absolute regular file of Release Watcher envelopes. Alternatively
// MEDIA_CORE_ACQUIRE_SYNC_COMMAND is an absolute executable path invoked with
// the fixed argv `events --json --after <cursor>`. No shell or caller-supplied
// argv is used.
// The cursor is an absolute path inside the state directory and is never a
// symlink.
func (c *Config) resolveAcquireTick(opts Options, stateDir string, lookup func(string) string) error {
	interval := strings.TrimSpace(opts.AcquireTickInterval)
	if interval == "" {
		interval = strings.TrimSpace(lookup("MEDIA_CORE_ACQUIRE_TICK_INTERVAL"))
	}
	if interval != "" {
		d, err := time.ParseDuration(interval)
		if err != nil || d < time.Minute || d > 24*time.Hour {
			return fmt.Errorf("MEDIA_CORE_ACQUIRE_TICK_INTERVAL %q must be between 1m and 24h", interval)
		}
		c.AcquireTickInterval = d
	}
	source := strings.TrimSpace(opts.AcquireSyncSource)
	if source == "" {
		source = strings.TrimSpace(lookup("MEDIA_CORE_ACQUIRE_SYNC_SOURCE"))
	}
	command := strings.TrimSpace(opts.AcquireSyncCommand)
	if command == "" {
		command = strings.TrimSpace(lookup("MEDIA_CORE_ACQUIRE_SYNC_COMMAND"))
	}
	switch strings.TrimSpace(lookup("MEDIA_CORE_ACQUIRE_SYNC_MCP")) {
	case "", "0":
	case "1":
		if c.AcquireTickInterval == 0 || c.Watcher.Endpoint == "" || source != "" || command != "" {
			return fmt.Errorf("MEDIA_CORE_ACQUIRE_SYNC_MCP requires an interval, configured watcher and no other event input")
		}
		c.AcquireSyncMCP = true
		// Checkpoints live next to the inbox. Never read or replace the
		// legacy global cursor while using fixed watch filters.
		return nil
	default:
		return fmt.Errorf("MEDIA_CORE_ACQUIRE_SYNC_MCP must be 0 or 1")
	}
	if command != "" {
		if !filepath.IsAbs(command) {
			return fmt.Errorf("MEDIA_CORE_ACQUIRE_SYNC_COMMAND %q must be an absolute path", command)
		}
		info, err := os.Lstat(command)
		if err != nil {
			return fmt.Errorf("acquire sync command %q: %w", command, err)
		}
		if info.Mode()&os.ModeSymlink != 0 || info.Mode()&0111 == 0 {
			return fmt.Errorf("acquire sync command %q must be an executable, non-symlinked file", command)
		}
	}
	c.AcquireSyncCommand = command
	if source != "" {
		if !filepath.IsAbs(source) {
			return fmt.Errorf("MEDIA_CORE_ACQUIRE_SYNC_SOURCE %q must be an absolute path", source)
		}
		abs, err := filepath.Abs(source)
		if err != nil {
			return fmt.Errorf("acquire sync source: %w", err)
		}
		info, err := os.Lstat(abs)
		if err != nil {
			return fmt.Errorf("acquire sync source %q: %w", abs, err)
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return fmt.Errorf("acquire sync source %q must be a regular, non-symlinked file", abs)
		}
		source = abs
	}
	c.AcquireSyncSource = source
	cursor := strings.TrimSpace(opts.AcquireCursor)
	if cursor == "" {
		cursor = strings.TrimSpace(lookup("MEDIA_CORE_ACQUIRE_CURSOR"))
	}
	if cursor == "" {
		cursor = filepath.Join(stateDir, "acquire-cursor.json")
	}
	if !filepath.IsAbs(cursor) {
		return fmt.Errorf("MEDIA_CORE_ACQUIRE_CURSOR %q must be an absolute path", cursor)
	}
	abs, err := filepath.Abs(cursor)
	if err != nil {
		return fmt.Errorf("acquire cursor: %w", err)
	}
	if !pathsOverlap(abs, stateDir) {
		return fmt.Errorf("MEDIA_CORE_ACQUIRE_CURSOR %q must be inside the state directory", cursor)
	}
	parent := filepath.Dir(abs)
	if info, err := os.Lstat(parent); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("acquire cursor parent %q must not be a symlink", parent)
	}
	if info, err := os.Lstat(abs); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("acquire cursor %q must not be a symlink", abs)
	}
	c.AcquireCursor = abs
	if c.AcquireTickInterval > 0 && c.AcquireSyncSource == "" && c.AcquireSyncCommand == "" {
		return fmt.Errorf("MEDIA_CORE_ACQUIRE_SYNC_SOURCE or MEDIA_CORE_ACQUIRE_SYNC_COMMAND is required when the tick interval is set")
	}
	return nil
}

// defaultStateDir returns $XDG_DATA_HOME/media-core (a relative XDG value
// is resolved against $HOME per the XDG specification) or
// $HOME/.local/share/media-core.
func defaultStateDir(lookup func(string) string) string {
	if xdg := lookup("XDG_DATA_HOME"); xdg != "" {
		if !filepath.IsAbs(xdg) {
			if home := lookup("HOME"); home == "" {
				return ""
			} else {
				xdg = filepath.Join(home, xdg)
			}
		}
		return filepath.Join(xdg, "media-core")
	}
	if home := lookup("HOME"); home != "" {
		return filepath.Join(home, ".local", "share", "media-core")
	}
	return ""
}

// resolveListener validates the listener address; the default is loopback
// and a non-loopback address never becomes the default.
func (c *Config) resolveListener(explicit string) error {
	addr := explicit
	if addr == "" {
		addr = DefaultListenAddr
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("listen addr %q: %w", addr, err)
	}
	n, err := strconv.ParseUint(port, 10, 16)
	if err != nil || n == 0 {
		return fmt.Errorf("listen addr %q: invalid port", addr)
	}
	if host == "" {
		return fmt.Errorf("listen addr %q: missing host", addr)
	}
	c.ListenAddr = net.JoinHostPort(host, strconv.FormatUint(n, 10))
	return nil
}

// resolvePublicOrigin validates an explicit public origin.
func (c *Config) resolvePublicOrigin(explicit string) error {
	if explicit == "" {
		return nil
	}
	u, err := url.Parse(explicit)
	if err != nil {
		return fmt.Errorf("public origin %q: %w", explicit, err)
	}
	if u.Scheme != "https" || u.Host == "" {
		return fmt.Errorf("public origin %q must be an https URL with a host", explicit)
	}
	if u.User != nil {
		return fmt.Errorf("public origin %q must not contain credentials", explicit)
	}
	c.PublicOrigin = explicit
	return nil
}

// validateRemote enforces that a non-loopback listener is never selected
// silently: it requires the explicit remote trio of allow-remote, an https
// public origin, and TLS certificate/key files. Binding itself is enforced
// by the serve lifecycle.
func (c *Config) validateRemote() error {
	if isLoopbackAddr(c.ListenAddr) {
		return nil
	}
	if !c.AllowRemote {
		return fmt.Errorf("listener %s is not loopback; explicit allow-remote is required", c.ListenAddr)
	}
	if c.PublicOrigin == "" {
		return fmt.Errorf("listener %s requires a https public origin", c.ListenAddr)
	}
	if c.TLSCertFile == "" || c.TLSKeyFile == "" {
		return fmt.Errorf("listener %s requires TLS certificate and key files", c.ListenAddr)
	}
	return nil
}

// validateTrustedLAN keeps the explicit LAN mode separate from the remote
// HTTPS trio: a private IP never infers LAN mode, and LAN mode never borrows
// the public-origin or TLS settings.
func (c *Config) validateTrustedLAN() error {
	if c.AllowRemote || c.PublicOrigin != "" || c.TLSCertFile != "" || c.TLSKeyFile != "" {
		return fmt.Errorf("trusted LAN cannot be combined with --allow-remote, --public-origin or TLS files")
	}
	if err := ValidateTrustedLANListen(c.ListenAddr); err != nil {
		return err
	}
	if c.LANHost == "" {
		return nil
	}
	return ValidateLANHost(c.LANHost)
}

// ValidateTrustedLANListen checks that a trusted LAN listener binds exactly
// one explicit private interface address: RFC1918 IPv4 or an IPv6 ULA in
// fc00::/7. Wildcards, public, loopback, link-local and multicast addresses
// are rejected so enabling LAN mode cannot silently expose a wider surface.
func ValidateTrustedLANListen(addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("trusted LAN listen addr %q: %w", addr, err)
	}
	n, err := strconv.ParseUint(port, 10, 16)
	if err != nil || n == 0 {
		return fmt.Errorf("trusted LAN listen addr %q: explicit port from 1 to 65535 is required", addr)
	}
	if host == "" {
		return fmt.Errorf("trusted LAN listen addr %q: an explicit private IP is required, not a wildcard", addr)
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return fmt.Errorf("trusted LAN listen addr %q: an explicit private IP is required, not %q", addr, host)
	}
	if ip.IsUnspecified() || ip.IsLoopback() || ip.IsMulticast() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return fmt.Errorf("trusted LAN listen addr %q: wildcard, loopback, link-local and multicast addresses are not allowed", addr)
	}
	if v4 := ip.To4(); v4 != nil {
		if strings.Contains(host, ":") {
			return fmt.Errorf("trusted LAN listen addr %q: use a plain IPv4 address, not an IPv4-mapped IPv6 address", addr)
		}
		rfc1918 := v4[0] == 10 ||
			(v4[0] == 172 && v4[1] >= 16 && v4[1] <= 31) ||
			(v4[0] == 192 && v4[1] == 168)
		if !rfc1918 {
			return fmt.Errorf("trusted LAN listen addr %q: public IPv4 addresses are not allowed; use an RFC1918 address", addr)
		}
		return nil
	}
	if ip[0]&0xfe == 0xfc {
		return nil
	}
	return fmt.Errorf("trusted LAN listen addr %q: IPv6 requires a ULA address in fc00::/7", addr)
}

// ValidateLANHost checks one explicit local DNS name. A scheme, port, path,
// wildcard, IP literal or mDNS .local name is rejected: only the configured
// hostname can be accepted by the HTTP Host/Origin boundary.
func ValidateLANHost(host string) error {
	host = strings.TrimSpace(host)
	if host == "" {
		return fmt.Errorf("lan host must not be empty")
	}
	if strings.ContainsAny(host, ":/?#@[] \t\r\n") || strings.Contains(host, "*") {
		return fmt.Errorf("lan host %q must be one DNS name without scheme, port, path or wildcard", host)
	}
	if strings.HasSuffix(host, ".") {
		return fmt.Errorf("lan host %q must not have a trailing dot", host)
	}
	if net.ParseIP(host) != nil {
		return fmt.Errorf("lan host %q must be a DNS name, not an IP address", host)
	}
	if strings.HasSuffix(strings.ToLower(host), ".local") {
		return fmt.Errorf("lan host %q uses .local mDNS; use a local DNS name in home.arpa instead", host)
	}
	if host != strings.ToLower(host) {
		return fmt.Errorf("lan host %q must be lowercase", host)
	}
	labels := strings.Split(host, ".")
	if len(labels) < 2 {
		return fmt.Errorf("lan host %q must be a fully qualified name such as media.home.arpa", host)
	}
	for _, label := range labels {
		if len(label) < 1 || len(label) > 63 {
			return fmt.Errorf("lan host %q has an invalid label length", host)
		}
		for i, r := range label {
			alnum := r >= 'a' && r <= 'z' || r >= '0' && r <= '9'
			if i == 0 || i == len(label)-1 {
				if !alnum {
					return fmt.Errorf("lan host %q has an invalid label %q", host, label)
				}
			} else if !alnum && r != '-' {
				return fmt.Errorf("lan host %q has an invalid label %q", host, label)
			}
		}
	}
	if len(host) > 253 {
		return fmt.Errorf("lan host %q exceeds the DNS name length limit", host)
	}
	return nil
}

func isLoopbackAddr(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// Diagnostics renders the configuration for logging and error messages.
// Secret values are redacted.
func (c *Config) Diagnostics() string {
	origin := c.PublicOrigin
	if origin == "" {
		origin = "<unset>"
	}
	lanHost := c.LANHost
	if lanHost == "" {
		lanHost = "<unset>"
	}
	downloader := c.NarouDownloaderScript
	if downloader == "" {
		downloader = "<unset>"
	}
	return fmt.Sprintf("stateDir=%s listen=%s publicOrigin=%s allowRemote=%t tlsCertFile=%s tlsKeyFile=%s trustedLan=%t lanHost=%s libraryRoot=%s narouDownloader=%s narouNode=%s ownerSecret=%s",
		c.StateDir, c.ListenAddr, origin, c.AllowRemote, c.TLSCertFile, c.TLSKeyFile, c.TrustedLAN, lanHost, c.LibraryRoot, downloader, c.NarouNodeBin, c.OwnerSecret)
}
