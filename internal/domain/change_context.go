package domain

import (
	"context"
	"crypto/rand"
)

type Channel string

const (
	Web        Channel = "web"
	MCPStdio   Channel = "mcp_stdio"
	MCPHTTP    Channel = "mcp_http"
	CLI        Channel = "cli"
	MachineAPI Channel = "machine_api"
	Runtime    Channel = "runtime"
)

// ChangeContext is a value snapshot for the transaction. It carries no
// credentials, caller-supplied names, idempotency keys or authority.
type ChangeContext struct {
	Channel   Channel
	Actor     string
	Origin    string
	RequestID string
	GroupID   string
}
type changeKey struct{}

func unknownChange() ChangeContext {
	return ChangeContext{Channel: "unknown", Actor: "unknown", Origin: "unknown"}
}

func ChangeFrom(ctx context.Context) ChangeContext {
	if c, ok := ctx.Value(changeKey{}).(ChangeContext); ok {
		return c
	}
	return unknownChange()
}

// Only transport adapters start commands. Explicit batches share this
// context across their members. A retry gets a fresh attempt and the
// existing journal decides whether a new transaction may record it.
func Command(ctx context.Context, ch Channel) context.Context {
	c := ChangeContext{Channel: ch, Origin: "command"}
	switch ch {
	case Web, MCPHTTP, MCPStdio:
		c.Actor = "shared_owner"
	case CLI:
		c.Actor = "local_process"
	case Runtime:
		c.Actor = "system"
		c.Origin = "automation"
	default:
		return context.WithValue(ctx, changeKey{}, unknownChange())
	}
	return startCommand(ctx, c)
}

// ClientCommand attributes HTTP calls to the authenticated, stable client ID.
func ClientCommand(ctx context.Context, id string) context.Context {
	if len(id) != 36 {
		return Command(ctx, "unknown")
	}
	return startCommand(ctx, ChangeContext{Channel: MCPHTTP, Actor: "mcp_client/" + id, Origin: "command"})
}

// MachineCommand takes the non-secret ID of a key already verified and scoped.
func MachineCommand(ctx context.Context, keyID string) context.Context {
	if keyID == "" || len(keyID) > 128 {
		return Command(ctx, "unknown")
	}
	return startCommand(ctx, ChangeContext{Channel: MachineAPI, Actor: "api_key/" + keyID, Origin: "command"})
}
func startCommand(ctx context.Context, c ChangeContext) context.Context {
	c.RequestID = rand.Text()[:26]
	c.GroupID = rand.Text()[:26]
	return context.WithValue(ctx, changeKey{}, c)
}

func AsImport(ctx context.Context) context.Context {
	c := ChangeFrom(ctx)
	if c.Origin == "automation" {
		return ctx
	}
	c.Origin = "import"
	return context.WithValue(ctx, changeKey{}, c)
}
func AsAutomation(ctx context.Context) context.Context {
	c := ChangeFrom(ctx)
	c.Origin = "automation"
	return context.WithValue(ctx, changeKey{}, c)
}
