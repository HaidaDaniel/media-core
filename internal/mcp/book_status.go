package mcp

import (
	"context"

	"github.com/HaidaDaniel/media-core/internal/app"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// ToolGetBookStatus is the composed bounded availability answer.
const ToolGetBookStatus = "get_book_status"

var getBookStatusSchema = map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"properties": map[string]any{
		"work_id": map[string]any{
			"type":        []any{"null", "string"},
			"description": "Resolve all editions of this work; multiple editions return choices instead of guessing.",
		},
		"edition_id": map[string]any{
			"type":        []any{"null", "string"},
			"description": "Select one exact edition. Provide exactly one of work_id or edition_id.",
		},
	},
}

type getBookStatusInput struct {
	WorkID    *string `json:"work_id"`
	EditionID *string `json:"edition_id"`
}

type bookStatusContinuation struct {
	Tool      string            `json:"tool"`
	Arguments map[string]string `json:"arguments"`
}

type bookStatusView struct {
	app.BookStatus
	Continuations []bookStatusContinuation `json:"continuations"`
}

func init() {
	trackTools(ToolGetBookStatus)
}

// RegisterBookStatusTools installs the composed read-only book status tool.
func RegisterBookStatusTools(s *Server) {
	AddTool(s, &mcpsdk.Tool{
		Name:        ToolGetBookStatus,
		Description: "Answer one bounded book-status question: what chapter is upstream, what is available locally by edition/language with counts and gaps, what translations exist (selected_chapters tracks current choices, read_translation lists individual publications, published_translations requires verified complete selection), and personal progress per unit. Provide exactly one of work_id or edition_id; a work with multiple editions returns choices instead of guessing. No chapter bodies, website fetches, Watcher scans or writes occur. Nullable fields distinguish unknown from zero; partial results and continuations to detail tools (get_library_edition, get_library_source, list_library_translations, get_watch_status/history) are explicit.",
		InputSchema: getBookStatusSchema,
		Annotations: externalReadAnnotations(),
	}, s.handleGetBookStatus)
}

func (s *Server) handleGetBookStatus(ctx context.Context, _ *mcpsdk.CallToolRequest, in getBookStatusInput) (*mcpsdk.CallToolResult, bookStatusView, error) {
	req := app.BookStatusRequest{}
	if in.WorkID != nil {
		req.WorkID = *in.WorkID
	}
	if in.EditionID != nil {
		req.EditionID = *in.EditionID
	}
	status, err := s.Service().GetBookStatus(ctx, s.watcher, req)
	if err != nil {
		return Failure(err), bookStatusView{}, nil
	}
	return nil, bookStatusView{
		BookStatus:    status,
		Continuations: bookStatusContinuations(status),
	}, nil
}

func bookStatusContinuations(status app.BookStatus) []bookStatusContinuation {
	out := []bookStatusContinuation{}
	seen := map[string]bool{}
	add := func(tool string, args map[string]string) {
		key := tool + "\x00" + args["work_id"] + "\x00" + args["edition_id"] + "\x00" + args["provider"] + "\x00" + args["source_id"]
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, bookStatusContinuation{Tool: tool, Arguments: args})
	}
	if status.Ambiguous {
		if status.Partial {
			add(ToolGetWork, map[string]string{"work_id": status.WorkID})
		}
		for _, choice := range status.Choices {
			add(ToolGetLibraryEdition, map[string]string{"edition_id": choice.EditionID})
			add(ToolGetBookStatus, map[string]string{"edition_id": choice.EditionID})
		}
		return out
	}
	if status.Status == "no_editions" {
		add(ToolGetLibraryWork, map[string]string{"work_id": status.WorkID})
		return out
	}
	if status.EditionID != "" {
		add(ToolGetLibraryEdition, map[string]string{"edition_id": status.EditionID})
		add(ToolListLibraryTranslations, map[string]string{"edition_id": status.EditionID})
		add(ToolGetLibraryTranslationProgress, map[string]string{"edition_id": status.EditionID})
	}
	for _, local := range status.Local {
		add(ToolGetLibrarySource, map[string]string{
			"provider": local.Provider, "source_id": local.SourceID, "edition_id": status.EditionID,
		})
	}
	byKey := map[string]app.BookLocalAvailability{}
	for _, local := range status.Local {
		byKey[local.Key] = local
	}
	for _, upstream := range status.Upstreams {
		local, ok := byKey[upstream.SourceKey]
		if !ok {
			continue
		}
		add(ToolGetWatchStatus, map[string]string{
			"edition_id": status.EditionID, "source_id": local.SourceID,
		})
		if upstream.State != "unlinked" {
			add(ToolGetWatchHistory, map[string]string{
				"edition_id": status.EditionID, "source_id": local.SourceID,
			})
		}
	}
	return out
}
