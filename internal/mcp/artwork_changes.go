package mcp

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/artwork"
	"github.com/HaidaDaniel/media-core/internal/store"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func init() {
	trackTools("select_artwork", "discover_book", "find_missing_artwork", "clear_artwork_cache")
}

type coverPick struct {
	RequestID string `json:"request_id"`
	Work      string `json:"work_id"`
	Edition   string `json:"edition_id,omitempty"`
	Token     string `json:"preview_token"`
	Action    string `json:"action"`
}
type discoveryInput struct {
	RequestID string `json:"request_id"`
	Work      string `json:"work_id"`
	Skip      bool   `json:"skip_cover,omitempty"`
}
type missingInput struct {
	Cursor string `json:"cursor,omitempty"`
	Limit  int    `json:"limit,omitempty"`
}
type missingItem struct {
	Work       artwork.MissingWork    `json:"work"`
	Status     string                 `json:"status"`
	Candidates []artworkCandidateView `json:"candidates"`
}
type missingView struct {
	Items []missingItem `json:"items"`
	Next  string        `json:"next_cursor"`
	Total int           `json:"total_missing"`
}
type clearInput struct {
	RequestID string `json:"request_id"`
	Confirm   bool   `json:"confirm"`
}

func coverError(err error) *app.AppError {
	switch {
	case errors.Is(err, store.ErrLocked):
		return app.NewAppError(app.ErrLocked, "cover cache is busy")
	case errors.Is(err, artwork.ErrRequestConflict), errors.Is(err, store.ErrRevisionMismatch):
		return app.NewAppError(app.ErrConflict, "request or catalog match changed")
	case errors.Is(err, store.ErrWorkNotFound):
		return app.NewAppError(app.ErrNotFound, "book not found")
	default:
		return artworkReadError(err)
	}
}

func coverTool[I, O any](s *Server, t *sdk.Tool, run func(context.Context, I) (O, error)) {
	AddTool(s, t, func(ctx context.Context, _ *sdk.CallToolRequest, in I) (*sdk.CallToolResult, O, error) {
		var empty O
		if problem := s.requireArtwork(); problem != nil {
			return Failure(problem), empty, nil
		}
		ctx, cancel := context.WithTimeout(ctx, artworkSearchBudget)
		defer cancel()
		out, err := run(ctx, in)
		if err != nil {
			return Failure(coverError(err)), empty, nil
		}
		return nil, out, nil
	})
}

func registerArtworkCommands(s *Server) {
	str := map[string]any{"type": "string", "minLength": 1}
	pick := map[string]any{"type": "object", "required": []string{"action", "work_id", "preview_token", "request_id"}, "additionalProperties": false,
		"properties": map[string]any{"work_id": str, "edition_id": str, "request_id": str, "preview_token": str, "action": map[string]any{"type": "string", "enum": []string{"select", "replace"}}}}
	coverTool(s, &sdk.Tool{Name: "select_artwork", Description: "Save a local search preview. Use replace only for explicitly approved replacement. Reuse request_id for an identical retry, even after preview expiry.", InputSchema: pick, Annotations: writeAnnotations()}, func(ctx context.Context, in coverPick) (artwork.Selection, error) {
		return s.artwork.service.SelectOnce(ctx, in.RequestID, in.Work, in.Edition, in.Token, in.Action == "replace")
	})
	coverTool(s, &sdk.Tool{Name: "discover_book", Description: "Send saved book titles to Shikimori. Add verified aliases and adaptations, filling only missing artwork unless skip_cover. Ambiguous results need review. Use a fresh request_id for a new lookup.", Annotations: externalWriteAnnotations()}, func(ctx context.Context, in discoveryInput) (artwork.CatalogResult, error) {
		if in.Work == "" || len(in.Work) > 64 {
			return artwork.CatalogResult{}, artwork.ErrInvalidInput
		}
		return s.artwork.service.DiscoverBookOnce(ctx, in.RequestID, in.Work, in.Skip)
	})
	coverTool(s, &sdk.Tool{Name: "find_missing_artwork", Description: "Send up to five uncovered titles to cover providers. Returns suggestions with preview tokens. Continue with next_cursor. No automatic selection.", Annotations: externalReadAnnotations()}, func(ctx context.Context, in missingInput) (missingView, error) {
		if in.Limit == 0 {
			in.Limit = 5
		}
		page, err := s.artwork.service.FindMissing(ctx, in.Cursor, in.Limit)
		if err != nil {
			return missingView{}, err
		}
		out := missingView{Items: []missingItem{}, Next: page.NextCursor, Total: page.Total}
		for _, item := range page.Items {
			out.Items = append(out.Items, missingItem{item.Work, item.Status, projectArtworkCandidates(item.Candidates).Candidates})
		}
		return out, nil
	})
	local := writeAnnotations()
	local.DestructiveHint = new(true)
	local.IdempotentHint = false
	coverTool(s, &sdk.Tool{Name: "clear_artwork_cache", Description: "Irreversibly delete cached bytes including selected covers. Selection records remain. Requires confirm=true and request_id. A replay never deletes new bytes.", Annotations: local}, func(ctx context.Context, in clearInput) (artwork.CacheReceipt, error) {
		if !in.Confirm {
			return artwork.CacheReceipt{}, artwork.ErrInvalidInput
		}
		return s.artwork.service.ClearCacheOnce(ctx, in.RequestID)
	})
}

type addedEntry struct {
	app.AdditionResult
	Discovery      *artwork.CatalogResult `json:"discovery,omitempty"`
	DiscoveryError string                 `json:"discovery_error,omitempty"`
}

// The local journal binds the opt-in before any provider call. Keep the
// committed book visible even if discovery fails or the client retries.
func (s *Server) createWithDiscovery(ctx context.Context, r *sdk.CallToolRequest, in createEntryInput) (*sdk.CallToolResult, addedEntry, error) {
	if in.SkipCover && !in.Discover {
		return Failure(app.NewAppError(app.ErrInvalidArgument, "skip_cover requires discover_book")), addedEntry{}, nil
	}
	result, saved, err := s.handleCreateEntry(ctx, r, in)
	out := addedEntry{AdditionResult: saved}
	if result != nil || err != nil || !in.Discover {
		return result, out, err
	}
	if !saved.Created || saved.EditionID == nil || in.Kind == nil {
		out.DiscoveryError = "not_created"
		return nil, out, nil
	}
	if kind, ok := artwork.ParseKind(*in.Kind); !ok || kind != artwork.KindBook {
		out.DiscoveryError = "not_a_book"
		return nil, out, nil
	}
	if problem := s.requireArtwork(); problem != nil {
		out.DiscoveryError = string(problem.Code)
		return nil, out, nil
	}
	ctx, cancel := context.WithTimeout(ctx, artworkSearchBudget)
	defer cancel()
	id := fmt.Sprintf("book-discovery-%x", sha256.Sum256([]byte(in.RequestID)))
	data, err := s.artwork.service.DiscoverBookOnce(ctx, id, saved.WorkID, in.SkipCover)
	if err != nil {
		out.DiscoveryError = string(coverError(err).Code)
	} else {
		out.Discovery = &data
	}
	return nil, out, nil
}
