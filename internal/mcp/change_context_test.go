package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/domain"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Observe the context at the typed handler, then forward to the production
// create handler and the real journal. No diagnostic tool is shipped.
func TestChangeContextConcurrentReplay(t *testing.T) {
	f := startLibraryFixture(t)
	s := New(f.service, nil)
	ctx, stop := context.WithTimeout(f.ctx, 10*time.Second)
	defer stop()
	seen := make(chan domain.ChangeContext, 6)
	canceled := make(chan struct{})
	var started atomic.Bool
	AddTool(s, &sdk.Tool{Name: "inspect_create", InputSchema: createEntrySchema}, func(ctx context.Context, req *sdk.CallToolRequest, in createEntryInput) (*sdk.CallToolResult, app.AdditionResult, error) {
		first := !started.Swap(true)
		seen <- domain.ChangeFrom(ctx)
		if first {
			<-ctx.Done()
			close(canceled)
			return nil, app.AdditionResult{}, ctx.Err()
		}
		return s.handleCreateEntry(ctx, req, in)
	})
	client := func(tr sdk.Transport) *sdk.ClientSession {
		c := sdk.NewClient(&sdk.Implementation{Name: "same-label", Version: "1"}, nil)
		sess, err := c.Connect(ctx, tr, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = sess.Close() })
		return sess
	}
	st, ct := sdk.NewInMemoryTransports()
	go s.Serve(ctx, st)
	local := client(ct)
	server := httptest.NewServer(s.StreamableHTTP(HTTPOptions{SecretReader: func() ([]byte, error) { return []byte("fixture"), nil }}))
	t.Cleanup(server.Close)
	remote := client(&sdk.StreamableClientTransport{Endpoint: server.URL, HTTPClient: &http.Client{Transport: bearerRoundTripper{"fixture"}}, MaxRetries: -1, DisableStandaloneSSE: true})
	makeCall := func(title string) *sdk.CallToolParams {
		return &sdk.CallToolParams{Name: "inspect_create", Arguments: map[string]any{"request_id": "same-key", "actor": map[string]string{"principal": "local", "origin": "user"}, "titles": []any{map[string]string{"text": title, "kind": "original", "provenance": "manual"}}}}
	}
	read := func() domain.ChangeContext {
		select {
		case record := <-seen:
			return record
		case <-ctx.Done():
			t.Fatal(ctx.Err())
			return domain.ChangeContext{}
		}
	}
	cancelCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	failed := make(chan error, 1)
	go func() { _, err := local.CallTool(cancelCtx, makeCall("first")); failed <- err }()
	a := read()
	// Arrival at the first handler happens before we dispatch the next call.
	b, err := remote.CallTool(ctx, makeCall("first"))
	if err != nil || b.IsError {
		t.Fatalf("commit: %v %v", err, b)
	}
	second := read()
	cancel()
	select {
	case <-canceled:
	case <-ctx.Done():
		t.Fatal("lost request cancellation")
	}
	if err := <-failed; err == nil {
		t.Fatal("cancelled call succeeded")
	}
	replay, err := local.CallTool(ctx, makeCall("first"))
	if err != nil || replay.IsError {
		t.Fatalf("replay: %v %v", err, replay)
	}
	third := read()
	x, _ := json.Marshal(b.StructuredContent)
	y, _ := json.Marshal(replay.StructuredContent)
	if string(x) != string(y) || len(x) < 10 {
		t.Fatal("stored reply changed")
	}
	bad, err := remote.CallTool(ctx, makeCall("other"))
	if err != nil || failureCode(t, bad) != "conflict" {
		t.Fatalf("conflict: %v", err)
	}
	fourth := read()
	if n, _ := counts(t, f.db); n != 1 {
		t.Fatalf("%d works", n)
	}
	t.Logf("channels %s %s %s %s, canceled=1 works=1 replay=identical changed=conflict", a.Channel, second.Channel, third.Channel, fourth.Channel)
	ids := map[string]bool{}
	for i, v := range []domain.ChangeContext{a, second, third, fourth} {
		want := []domain.Channel{domain.MCPStdio, domain.MCPHTTP}[i%2]
		if v.Channel != want || v.Actor != "shared_owner" || v.Origin != "command" || v.RequestID == "" || v.GroupID == "" || ids[v.GroupID] || ids[v.RequestID] {
			t.Errorf("bad attribution for call %d", i)
		}
		ids[v.GroupID] = true
		ids[v.RequestID] = true
	}
}
