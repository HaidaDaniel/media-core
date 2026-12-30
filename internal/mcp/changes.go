package mcp

import (
	"context"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func init() { trackTools("preview_edits", "confirm_edits") }

func addEditTool[I, O any](s *Server, tool *sdk.Tool, run func(context.Context, I) (O, error)) {
	AddTool(s, tool, func(ctx context.Context, _ *sdk.CallToolRequest, in I) (*sdk.CallToolResult, O, error) {
		out, err := run(ctx, in)
		if err != nil {
			var zero O
			return Failure(err), zero, nil
		}
		return nil, out, nil
	})
}

func registerEditTools(s *Server) {
	addEditTool(s, &sdk.Tool{Name: "preview_edits", Description: "Preview one undo by seq, reverse an explicit batch by group_id, or supply 1–16 edits. Each needs edition_id and original base_revision. Use progress_recorded with unit and position, or rating_set with rating 1–10. Show changes before confirming. Blocked groups have no token.", Annotations: readOnlyAnnotations()}, s.Service().PreviewEdits)
	hints := writeAnnotations()
	destructive := true
	hints.DestructiveHint = &destructive
	addEditTool(s, &sdk.Tool{Name: "confirm_edits", Description: "Only after approval, send the exact preview input as intent, its five-minute token, confirm=true and a new request_id. Retry identical input with the same ID after a lost response. On conflict refresh the preview.", Annotations: hints}, s.Service().CommitEdits)
}
