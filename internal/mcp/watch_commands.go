package mcp

import (
	"context"
	"time"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/domain"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func init() { trackTools("preview_watch", "confirm_watch", "change_watch") }

type watchControl struct {
	watchTargetInput
	app.WatchAction
}

func watchInput(action string) map[string]any {
	str := map[string]any{"type": "string"}
	props := map[string]any{"url": str, "title": str, "edition_id": str, "watch_id": str}
	required := []string{"url"}
	switch action {
	case "confirm_watch":
		props["request_id"] = str
		props["monitor"] = map[string]any{"type": "boolean"}
		props["expect_new"] = map[string]any{"type": "boolean"}
		props["distinct_token"] = str
		required = append(required, "request_id", "monitor")
	case "change_watch":
		props = map[string]any{
			"edition_id": str, "source_id": str,
			"action":           map[string]any{"type": "string", "enum": []string{"pause", "resume", "interval", "disconnect", "reconnect", "scan"}},
			"revision":         map[string]any{"type": "integer"},
			"interval_seconds": map[string]any{"type": "integer"},
		}
		required = []string{"edition_id", "source_id", "action", "revision"}
	}
	return map[string]any{"type": "object", "properties": props, "required": required, "additionalProperties": false}
}

// The SDK schema checks types. Also inspect raw input to reject duplicate
// decisions and oversized messages exactly as the browser does.
func watchTool[T any](s *Server, name, description string, annotations *sdk.ToolAnnotations, run func(context.Context, T) (app.WatchView, error)) {
	AddTool(s, &sdk.Tool{Name: name, Description: description, Annotations: annotations, InputSchema: watchInput(name)}, func(ctx context.Context, r *sdk.CallToolRequest, in T) (*sdk.CallToolResult, watchStatusView, error) {
		if !app.ValidWatchBody(r.Params.Arguments) {
			return Failure(app.NewAppError(app.ErrInvalidArgument, "invalid watch request")), watchStatusView{}, nil
		}
		ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
		defer cancel()
		v, err := run(ctx, in)
		if err != nil {
			return Failure(err), watchStatusView{}, nil
		}
		return nil, projectWatchStatus(v), nil
	})
}

func externalWriteAnnotations() *sdk.ToolAnnotations {
	yes := true
	return &sdk.ToolAnnotations{OpenWorldHint: &yes, DestructiveHint: &yes}
}

func registerWatchCommands(s *Server) {
	watchTool(s, "preview_watch", "Check a Narou book root and title matches without subscribing or scanning. Pin any chosen remote.watch_id and edition_id on confirmation.", externalReadAnnotations(), func(ctx context.Context, in app.WatchBook) (app.WatchView, error) {
		return s.Service().PreviewWatch(ctx, s.watcher, in)
	})
	watchTool(s, "confirm_watch", "Save a confirmed title and source. monitor=true can create or adopt a remote watch. Reuse request_id on retry. Set expect_new for a new edition and distinct_token only for an explicit distinct choice. On uncertainty preview again and pin watch_id.", externalWriteAnnotations(), func(ctx context.Context, in app.WatchConfirmation) (app.WatchView, error) {
		return s.Service().ConfirmWatch(ctx, s.watcher, in, app.Actor{Principal: "local", Origin: domain.OriginUser})
	})
	watchTool(s, "change_watch", "Use current link revision. Pause, resume, interval (>=60 seconds) and explicit scan affect the upstream. Disconnect locally only after confirmation. Reconnect does not enable downloads. On uncertainty get_watch_status first. Repeating a lost scan at the current revision acknowledges unknown outcome only.", externalWriteAnnotations(), func(ctx context.Context, in watchControl) (app.WatchView, error) {
		return s.Service().ChangeWatch(ctx, s.watcher, in.EditionID, in.SourceID, in.WatchAction)
	})
}
