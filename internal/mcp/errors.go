// Package mcp is the MCP stdio transport adapter for media-core. It owns
// protocol framing, capability initialization and the typed result/error
// translation of shared-service calls. Every domain rule stays in the
// shared service (internal/app); nothing in this package re-implements
// one. Both stdio and Streamable HTTP use the same typed results.
package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/HaidaDaniel/media-core/internal/app"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// The SDK infers and validates the success schema even when a typed
// handler returns Failure plus the zero value of Out. A failed operation
// has no success DTO. Keep its wire error intact on both transports.
func omitFailedOutput(next mcpsdk.MethodHandler) mcpsdk.MethodHandler {
	return func(ctx context.Context, method string, req mcpsdk.Request) (mcpsdk.Result, error) {
		result, err := next(ctx, method, req)
		if call, ok := result.(*mcpsdk.CallToolResult); ok && call != nil && call.IsError {
			call.StructuredContent = nil
		}
		return result, err
	}
}

// Result renders a successful tool payload as the single JSON text
// content of the tool result. The payload is a shared-service view and is
// carried through unchanged.
func Result(payload any) *mcpsdk.CallToolResult {
	data, err := json.Marshal(payload)
	if err != nil {
		slog.Error("mcp: cannot render tool result", "error", err)
		return Failure(app.NewAppError(app.ErrInternalError, "rendering the tool result"))
	}
	return &mcpsdk.CallToolResult{
		Content: []mcpsdk.Content{&mcpsdk.TextContent{Text: string(data)}},
	}
}

// Failure renders an error as an error tool result. A typed application
// error keeps its stable code, message, details and retryability in the
// transport-visible wire error object shared by every adapter; any other
// error is reported as an internal error. The result is a tool error, not
// a protocol error, so the client model can see it and react.
func Failure(err error) *mcpsdk.CallToolResult {
	var ae *app.AppError
	if errors.As(err, &ae) {
		return errorResult(ae.WireError())
	}
	if err != nil {
		slog.Error("mcp: unclassified tool error", "error", err)
	}
	return errorResult(&app.Error{
		Code:    string(app.ErrInternalError),
		Message: "internal error",
	})
}

func errorResult(wire *app.Error) *mcpsdk.CallToolResult {
	data, err := json.Marshal(wire)
	if err != nil {
		data = []byte(`{"code":"internal_error","message":"rendering the error"}`)
	}
	return &mcpsdk.CallToolResult{
		IsError: true,
		Content: []mcpsdk.Content{&mcpsdk.TextContent{Text: string(data)}},
	}
}
