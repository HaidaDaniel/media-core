package mcp

import (
	"context"

	"github.com/HaidaDaniel/media-core/internal/store"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func init() { trackTools("get_access", "preview_access", "confirm_access") }

type accessQuery struct {
	WorkID string `json:"work_id,omitempty"`
}

func registerAccess(s *Server) {
	addServiceTool(s, &sdk.Tool{Name: "get_access", Annotations: readOnlyAnnotations(), Description: "Read effective MCP profile, global pause and optional work_id lock. Owners see up to 100 client IDs and locks and 50 recent decisions. No keys."}, func(ctx context.Context, q accessQuery) (store.PolicyState, error) {
		return s.Service().AccessStatus(ctx, q.WorkID)
	})
	schema := map[string]any{
		"type": "object", "additionalProperties": false, "required": []string{"action"},
		"properties": map[string]any{
			"action":    map[string]any{"type": "string", "enum": []string{"pause", "resume", "lock", "unlock", "assign"}},
			"work_id":   map[string]any{"type": "string"},
			"client_id": map[string]any{"type": "string"},
			"profile":   map[string]any{"type": "string", "enum": []string{"full", "admin", "editor", "reader", "assistant"}},
		},
	}
	addServiceTool(s, &sdk.Tool{Name: "preview_access", Annotations: readOnlyAnnotations(), InputSchema: schema, Description: "Preview global pause, work lock by work_id or assign another client_id a profile. Only web or CLI owner may resume or unlock. Review the affected target before confirmation."}, s.Service().PreviewAccess)
	hints := writeAnnotations()
	hints.IdempotentHint = false
	addServiceTool(s, &sdk.Tool{Name: "confirm_access", Annotations: hints, Description: "After explicit approval pass unchanged five-minute preview and confirm=true. Check get_access after lost reply. Use web or CLI owner to lift blocks."}, s.Service().ConfirmAccess)
}
