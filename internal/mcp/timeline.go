package mcp

import (
	"context"
	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/store"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const ToolListChanges = "list_changes"
const ToolGetChange = "get_change"

type changeInput struct {
	Seq int64 `json:"seq"`
}

func init() { trackTools(ToolListChanges, ToolGetChange) }

func RegisterTimelineTools(s *Server) {
	AddTool(s, &sdk.Tool{Name: ToolListChanges, Description: "Read committed changes newest first. Optional type is an operation name. UTC from is inclusive, until exclusive. Limit 1–50, default 25. Reuse the same filters with next_cursor. Earlier activity is incomplete.", Annotations: readOnlyAnnotations()},
		func(ctx context.Context, _ *sdk.CallToolRequest, q app.TimelineQuery) (*sdk.CallToolResult, app.TimelinePage, error) {
			out, err := s.Service().ListChanges(ctx, q)
			if err != nil {
				return Failure(err), app.TimelinePage{}, nil
			}
			return nil, out, nil
		})
	AddTool(s, &sdk.Tool{Name: ToolGetChange, Description: "Read one change by seq, including retained title changes and bounded job or watch details. Does not return note or chapter bodies.", Annotations: readOnlyAnnotations()},
		func(ctx context.Context, _ *sdk.CallToolRequest, in changeInput) (*sdk.CallToolResult, store.ChangeDetail, error) {
			out, err := s.Service().GetChange(ctx, in.Seq)
			if err != nil {
				return Failure(err), store.ChangeDetail{}, nil
			}
			return nil, out, nil
		})
}
