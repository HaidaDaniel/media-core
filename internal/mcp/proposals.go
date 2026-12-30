package mcp

import sdk "github.com/modelcontextprotocol/go-sdk/mcp"

func init() { trackTools("list_proposals", "propose_edits", "decide_proposal") }

func registerProposals(s *Server) {
	addServiceTool(s, &sdk.Tool{Name: "list_proposals", Annotations: readOnlyAnnotations(), Description: "Review 10 proposal diffs. Optional status pending, stale, applied, rejected or expired. Use next as before. Restricted profiles see only their own."}, s.Service().ListProposals)
	addServiceTool(s, &sdk.Tool{Name: "propose_edits", Annotations: appendAnnotations(), Description: "Stage 1–16 personal edits for 24h without applying. Use preview_edits format with base_revision. Retry same request_id and edits. Assistant may propose only."}, s.Service().ProposeEdits)
	schema := map[string]any{"type": "object", "additionalProperties": false, "required": []string{"seq", "version", "action", "confirm"}, "properties": map[string]any{
		"seq":     map[string]any{"type": "integer", "minimum": 1},
		"version": map[string]any{"type": "string"},
		"action":  map[string]any{"type": "string", "enum": []string{"approve", "reject"}},
		"confirm": map[string]any{"type": "boolean"},
	}}
	addServiceTool(s, &sdk.Tool{Name: "decide_proposal", Annotations: writeAnnotations(), InputSchema: schema, Description: "Full owner only. After explicit review send seq, unchanged version, action and confirm=true. Only applied means saved. Use receipt.group_id for undo preview."}, s.Service().DecideProposal)
}
