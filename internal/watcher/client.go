// Package watcher adapts the fixed Release Watcher tool set. There is no
// arbitrary tool invocation, CLI fallback or endpoint supplied by a client.
package watcher

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/HaidaDaniel/media-core/internal/config"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Failure is deliberately safe for diagnostic reports. Provider messages,
// response bodies, authorization headers and local filenames stay private.
type Failure string

func (e Failure) Error() string { return string(e) }

const (
	Disabled       Failure = "watcher_disabled"
	Unauthorized   Failure = "watcher_unauthorized"
	Unavailable    Failure = "watcher_unavailable"
	TimedOut       Failure = "watcher_timeout"
	Unsupported    Failure = "watcher_unsupported"
	WriteDisabled  Failure = "watcher_write_disabled"
	Invalid        Failure = "watcher_invalid_request"
	Malformed      Failure = "watcher_invalid_response"
	RateLimited    Failure = "watcher_rate_limited"
	NotFound       Failure = "watcher_not_found"
	Stale          Failure = "watcher_stale_generation"
	CursorLost     Failure = "watcher_cursor_lost"
	Partial        Failure = "watcher_partial"
	Inactive       Failure = "watcher_inactive"
	BindingChanged Failure = "watcher_binding_changed"
	ScanUnknown    Failure = "watcher_scan_unknown"
	ScanFailed     Failure = "watcher_scan_failed"
	Uncertain      Failure = "watcher_reconciliation_required"
	Denied         Failure = "watcher_policy_denied"
)

const maxResponse = 8 << 20

type Client struct {
	cfg     config.WatcherMCP
	timeout time.Duration
}

func New(cfg config.WatcherMCP) (*Client, error) {
	if cfg.Validate() != nil {
		return nil, Invalid
	}
	if cfg.Endpoint == "" {
		return nil, Disabled
	}
	return &Client{cfg: cfg, timeout: 10 * time.Second}, nil
}

func readToken(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		return "", Unauthorized
	}
	f, err := os.Open(path)
	if err != nil {
		return "", Unauthorized
	}
	defer f.Close()
	actual, err := f.Stat()
	if err != nil || !os.SameFile(actual, info) || actual.Mode().Perm()&0077 != 0 {
		return "", Unauthorized
	}
	raw, err := io.ReadAll(io.LimitReader(f, 4097))
	token := strings.TrimSuffix(strings.TrimSuffix(string(raw), "\n"), "\r")
	if err != nil || len(raw) > 4096 || len(token) < 32 || strings.IndexFunc(token, func(r rune) bool { return r < 33 || r > 126 }) >= 0 {
		return "", Unauthorized
	}
	return token, nil
}

type transport struct {
	base     *http.Transport
	endpoint string
	token    string
}

func (t transport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.String() != t.endpoint {
		return nil, Invalid
	}
	r := req.Clone(req.Context())
	r.Header.Set("Authorization", "Bearer "+t.token)
	res, err := t.base.RoundTrip(r)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case 401, 403:
		return nil, Unauthorized
	case 429:
		return nil, RateLimited
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, Unavailable
	}
	// Stateless server only. Bound JSON and SSE responses before SDK decoding.
	b, err := io.ReadAll(io.LimitReader(res.Body, maxResponse+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxResponse {
		return nil, Malformed
	}
	res.Body = io.NopCloser(bytes.NewReader(b))
	return res, nil
}

func transportError(ctx context.Context, err error) error {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) {
		return TimedOut
	}
	var failure Failure
	if errors.As(err, &failure) {
		return failure
	}
	return Unavailable
}

// Each call uses a short-lived, stateless session. Re-probe the advertised
// tools and reread the operator secret after restarts or changes to access.
func (c *Client) call(parent context.Context, name string, args, out any) error {
	return c.callListed(parent, name, args, out, callOptions{})
}

type callOptions struct {
	canScan   *bool
	allowScan func(context.Context) bool
}

// Only an advertised tool in the authenticated session enables the control.
// Never trust a capability flag from a watch record itself.
func (c *Client) callListed(parent context.Context, name string, args, out any, opts callOptions) error {
	write := false
	switch name {
	case "list_watches", "get_watch", "list_events", "list_release_inventory":
	case "add_watch", "pause_watch", "resume_watch", "set_watch_interval", "scan_watch":
		write = true
	default:
		return Unsupported
	}
	token, err := readToken(c.cfg.TokenFile)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(parent, c.timeout)
	defer cancel()
	base := &http.Transport{MaxResponseHeaderBytes: 64 << 10, DisableCompression: true}
	defer base.CloseIdleConnections()
	httpClient := &http.Client{Timeout: c.timeout, Transport: transport{base, c.cfg.Endpoint, token},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	sdk := mcp.NewClient(&mcp.Implementation{Name: "media-core", Version: "1"}, &mcp.ClientOptions{Logger: slog.New(slog.DiscardHandler)})
	session, err := sdk.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: c.cfg.Endpoint, HTTPClient: httpClient, MaxRetries: -1, DisableStandaloneSSE: true}, nil)
	if err != nil {
		return transportError(ctx, err)
	}
	defer session.Close()
	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		return transportError(ctx, err)
	}
	if tools.NextCursor != "" || len(tools.Tools) > 128 {
		return Partial
	}
	available := map[string]bool{}
	for _, tool := range tools.Tools {
		if tool == nil || tool.Name == "" || available[tool.Name] {
			return Malformed
		}
		available[tool.Name] = true
	}
	if opts.canScan != nil {
		*opts.canScan = available["scan_watch"] && available["get_watch"]
	}
	if !available[name] {
		if write {
			return WriteDisabled
		}
		return Unsupported
	}
	// A mutation needs its read-back tools even when a previous session saw them.
	if name == "scan_watch" && !available["get_watch"] {
		return Unsupported
	}
	if name == "add_watch" && (!available["list_watches"] || !available["get_watch"]) {
		return Unsupported
	}
	// Discovery may have waited on another process. Recheck local consent
	// after discovery, before emitting the single external write.
	if name == "scan_watch" && (opts.allowScan == nil || !opts.allowScan(ctx)) {
		return BindingChanged
	}
	response, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		return transportError(ctx, err)
	}
	return decode(response, out)
}

func decode(result *mcp.CallToolResult, out any) error {
	if result == nil || result.StructuredContent == nil {
		return Malformed
	}
	data, err := json.Marshal(result.StructuredContent)
	if err != nil || len(data) > maxResponse {
		return Malformed
	}
	// Release Watcher also emits the original JSON as text. The generic SDK
	// decodes structured numbers through float64. Keep exact extension values
	// only when the two encodings describe the same SDK projection.
	if len(result.Content) == 1 {
		if text, ok := result.Content[0].(*mcp.TextContent); ok {
			var value any
			raw := []byte(text.Text)
			if json.Unmarshal(raw, &value) != nil {
				return Malformed
			}
			projected, err := json.Marshal(value)
			if err != nil || !bytes.Equal(projected, data) {
				return Malformed
			}
			data = raw
		}
	}
	if result.IsError {
		// scan_watch includes retry timing and the last success even on a
		// structured rejection. Decode into a private, validated wire type.
		if wire, ok := out.(*scanWire); ok && json.Unmarshal(data, wire) != nil {
			return Malformed
		}
		var body struct {
			Error struct {
				Code string `json:"code"`
			} `json:"error"`
		}
		if json.Unmarshal(data, &body) != nil {
			return Malformed
		}
		switch body.Error.Code {
		case "not_found":
			return NotFound
		case "invalid_cursor":
			return CursorLost
		case "stale_generation":
			return Stale
		case "mcp_rate_limited", "rate_limited", "scan_rate_limited":
			return RateLimited
		case "invalid_argument":
			return Invalid
		case "policy_denied", "source_policy_denied":
			return Denied
		case "write_disabled", "writes_disabled":
			return WriteDisabled
		case "watch_inactive":
			return Inactive
		case "timeout", "source_timeout", "scan_interrupted":
			return TimedOut
		default:
			return Unavailable
		}
	}
	if json.Unmarshal(data, out) != nil {
		return Malformed
	}
	return nil
}
