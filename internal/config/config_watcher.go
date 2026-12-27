package config

import (
	"errors"
	"net"
	"net/url"
	"path/filepath"
	"strings"
)

// WatcherMCP is a deployment setting. Neither field is a browser input.
type WatcherMCP struct {
	Endpoint  string
	TokenFile string
}

func (w WatcherMCP) Validate() error {
	if w == (WatcherMCP{}) {
		return nil
	}
	invalid := errors.New("watcher requires a fixed /mcp endpoint and an absolute token file")
	u, err := url.Parse(w.Endpoint)
	if err != nil || u.User != nil || u.Hostname() == "" || u.EscapedPath() != "/mcp" || strings.ContainsAny(w.Endpoint, "?#") ||
		!filepath.IsAbs(w.TokenFile) || filepath.Clean(w.TokenFile) != w.TokenFile {
		return invalid
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && net.ParseIP(u.Hostname()).IsLoopback()) {
		return invalid
	}
	return nil
}
