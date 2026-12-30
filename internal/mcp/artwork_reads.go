package mcp

import (
	"context"
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/artwork"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Artwork read tool names.
const (
	ToolListArtworkProviders = "list_artwork_providers"
	ToolSearchArtwork        = "search_artwork"
	ToolGetArtworkPreview    = "get_artwork_preview"
	ToolGetArtworkImage      = "get_artwork_image"
)

const artworkSearchBudget = 25 * time.Second

type artworkRuntime struct {
	service *artwork.Service
	enabled bool
}

var listArtworkProvidersSchema = map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"properties":           map[string]any{},
}

func artworkKindValues() []any {
	values := []domain.EditionKind{
		domain.KindAnime, domain.KindManga, domain.KindManhwa, domain.KindManhua,
		domain.KindBook, domain.KindWebNovel, domain.KindLightNovel,
		domain.KindMovie, domain.KindTV, domain.KindGame, domain.KindVisualNovel,
		domain.KindOther, domain.KindUnknown,
	}
	out := make([]any, 0, len(values))
	for _, value := range values {
		out = append(out, string(value))
	}
	return out
}

func artworkStringList(description string) map[string]any {
	return map[string]any{
		"type":        "array",
		"maxItems":    5,
		"items":       map[string]any{"type": "string", "maxLength": 200},
		"description": description,
	}
}

var searchArtworkSchema = map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"required":             []any{"title", "kind"},
	"properties": map[string]any{
		"title": map[string]any{
			"type":        "string",
			"minLength":   1,
			"maxLength":   200,
			"description": "Primary title to search for. Explicit user action; no library list calls providers.",
		},
		"kind": map[string]any{
			"type":        "string",
			"enum":        artworkKindValues(),
			"description": "Media kind; manhwa/manhua map to manga, web_novel/light_novel map to book, unsupported kinds return no candidates.",
		},
		"alternatives": artworkStringList("Bounded alternative titles or EN aliases matched by the service."),
		"references":   artworkStringList("Existing reference URLs compared locally for a provenance boost; never fetched."),
	},
}

var getArtworkPreviewSchema = map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"required":             []any{"preview_token"},
	"properties": map[string]any{
		"preview_token": map[string]any{
			"type":        "string",
			"minLength":   1,
			"maxLength":   256,
			"description": "Short-lived opaque preview handle returned by search_artwork.",
		},
	},
}

var getArtworkImageSchema = map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"required":             []any{"artwork_id"},
	"properties": map[string]any{
		"artwork_id": map[string]any{
			"type":        "string",
			"minLength":   1,
			"maxLength":   128,
			"description": "Saved artwork selection ID; bytes come from the local state-directory cache, never from a provider URL.",
		},
	},
}

type searchArtworkInput struct {
	Title        string   `json:"title"`
	Kind         string   `json:"kind"`
	Alternatives []string `json:"alternatives"`
	References   []string `json:"references"`
}

type artworkTokenInput struct {
	PreviewToken string `json:"preview_token"`
}

type getArtworkImageInput struct {
	ArtworkID string `json:"artwork_id"`
}

type artworkProvidersView struct {
	Providers []artwork.ProviderInfo `json:"providers"`
}

type artworkCandidateView struct {
	Provider          string   `json:"provider"`
	ExternalID        string   `json:"external_id"`
	Title             string   `json:"title"`
	AlternativeTitles []string `json:"alternative_titles"`
	Kind              string   `json:"kind"`
	SourceURL         string   `json:"source_url"`
	AttributionURL    string   `json:"attribution_url"`
	PreviewToken      string   `json:"preview_token"`
	Score             float64  `json:"score"`
	Reason            string   `json:"reason"`
}

type searchArtworkView struct {
	Candidates []artworkCandidateView `json:"candidates"`
}

func init() {
	trackTools(ToolListArtworkProviders, ToolSearchArtwork, ToolGetArtworkPreview, ToolGetArtworkImage)
}

// WithArtwork attaches the shared artwork discovery service and its explicit
// enabled state. A nil service with enabled=false keeps discovery disabled
// without affecting catalog or library tools.
func (s *Server) WithArtwork(service *artwork.Service, enabled bool) *Server {
	s.artwork = &artworkRuntime{service: service, enabled: enabled}
	return s
}

// RegisterArtworkReadTools installs the read-only provider, search, preview
// and saved-image tools. Selection, discovery metadata changes and cache
// clearing remain explicit write operations outside this task.
func RegisterArtworkReadTools(s *Server) {
	AddTool(s, &mcpsdk.Tool{
		Name:        ToolListArtworkProviders,
		Description: "List the configured cover artwork providers and supported media kinds. Returns provider metadata only; no provider HTTP request is made and library reads never call providers. When artwork discovery is disabled or not configured this returns a clear config_error without affecting catalog tools.",
		InputSchema: listArtworkProvidersSchema,
		Annotations: readOnlyAnnotations(),
	}, s.handleListArtworkProviders)
	AddTool(s, &mcpsdk.Tool{
		Name:        ToolSearchArtwork,
		Description: "Explicitly search configured cover providers using the supplied title and up to five alternative titles/EN aliases plus local reference matches. No page or library list invokes providers, no candidate is selected automatically and no arbitrary fetch URL is accepted. Returns compact provenance, match score/reason and a short-lived opaque preview_token selection handle for each candidate with a valid bounded preview image.",
		InputSchema: searchArtworkSchema,
		Annotations: externalReadAnnotations(),
	}, s.handleSearchArtwork)
	AddTool(s, &mcpsdk.Tool{
		Name:        ToolGetArtworkPreview,
		Description: "Retrieve the bounded local preview image bytes for a short-lived preview_token returned by search_artwork. This is a local preview-store read with expiry and no provider fetch; expired or unknown handles return not_found. The result is an MCP image content block with its image MIME type, independent of any browser session.",
		InputSchema: getArtworkPreviewSchema,
		Annotations: readOnlyAnnotations(),
	}, s.handleGetArtworkPreview)
	AddTool(s, &mcpsdk.Tool{
		Name:        ToolGetArtworkImage,
		Description: "Retrieve the bounded saved cover image bytes for a saved artwork_id from the local cache, without requiring a browser cookie or contacting a provider. A missing cache file or unknown selection fails explicitly and never refetches a provider URL; the result is an MCP image content block with its image MIME type.",
		InputSchema: getArtworkImageSchema,
		Annotations: readOnlyAnnotations(),
	}, s.handleGetArtworkImage)
}

func (s *Server) requireArtwork() *app.AppError {
	if s.artwork == nil {
		return app.NewAppError(app.ErrConfigError, "artwork discovery is not configured")
	}
	if !s.artwork.enabled || s.artwork.service == nil {
		return app.NewAppError(app.ErrConfigError, "artwork discovery is disabled")
	}
	return nil
}

func artworkReadError(err error) *app.AppError {
	switch {
	case errors.Is(err, artwork.ErrDisabled):
		return app.NewAppError(app.ErrConfigError, "artwork discovery is disabled")
	case errors.Is(err, artwork.ErrInvalidInput):
		return app.NewAppError(app.ErrInvalidArgument, err.Error())
	case errors.Is(err, artwork.ErrUnknownPreview), errors.Is(err, store.ErrArtworkNotFound):
		return app.NewAppError(app.ErrNotFound, "artwork candidate or selection not found")
	case errors.Is(err, store.ErrArtworkExists):
		return app.NewAppError(app.ErrConflict, "a user-selected cover already exists; pass replace to change it")
	case errors.Is(err, artwork.ErrCacheFull):
		return app.NewAppError(app.ErrConflict, "the cover cache is full; remove a selection or clear the cache before adding another cover")
	case errors.Is(err, artwork.ErrUpstream):
		return app.NewAppError(app.ErrInternalError, "cover providers are unavailable")
	case errors.Is(err, artwork.ErrCacheRef):
		return app.NewAppError(app.ErrInvalidArgument, "invalid artwork id")
	case errors.Is(err, os.ErrNotExist):
		return app.NewAppError(app.ErrNotFound, "artwork image bytes are missing from local cache")
	default:
		return app.NewAppError(app.ErrStorageError, "artwork operation failed")
	}
}

func (s *Server) handleListArtworkProviders(_ context.Context, _ *mcpsdk.CallToolRequest, _ struct{}) (*mcpsdk.CallToolResult, artworkProvidersView, error) {
	if appErr := s.requireArtwork(); appErr != nil {
		return Failure(appErr), artworkProvidersView{}, nil
	}
	providers := s.artwork.service.Providers()
	if providers == nil {
		providers = []artwork.ProviderInfo{}
	}
	return nil, artworkProvidersView{Providers: providers}, nil
}

func (s *Server) handleSearchArtwork(ctx context.Context, _ *mcpsdk.CallToolRequest, in searchArtworkInput) (*mcpsdk.CallToolResult, searchArtworkView, error) {
	if appErr := s.requireArtwork(); appErr != nil {
		return Failure(appErr), searchArtworkView{}, nil
	}
	searchCtx, cancel := context.WithTimeout(ctx, artworkSearchBudget)
	defer cancel()
	candidates, err := s.artwork.service.Search(searchCtx, artwork.SearchInput{
		Title: in.Title, Kind: artwork.Kind(in.Kind),
		Alternatives: in.Alternatives, References: in.References,
	})
	if err != nil {
		return Failure(artworkReadError(err)), searchArtworkView{}, nil
	}
	return nil, projectArtworkCandidates(candidates), nil
}

func projectArtworkCandidates(candidates []artwork.ScoredCandidate) searchArtworkView {
	view := searchArtworkView{Candidates: make([]artworkCandidateView, 0, len(candidates))}
	for _, candidate := range candidates {
		alternatives := candidate.AlternativeTitles
		if alternatives == nil {
			alternatives = []string{}
		}
		view.Candidates = append(view.Candidates, artworkCandidateView{
			Provider: candidate.Provider, ExternalID: candidate.ExternalID,
			Title: candidate.Title, AlternativeTitles: alternatives, Kind: candidate.Kind,
			SourceURL: candidate.SourceURL, AttributionURL: candidate.AttributionURL,
			PreviewToken: candidate.PreviewToken, Score: candidate.Score, Reason: candidate.Reason,
		})
	}
	return view
}

func (s *Server) handleGetArtworkPreview(_ context.Context, _ *mcpsdk.CallToolRequest, in artworkTokenInput) (*mcpsdk.CallToolResult, any, error) {
	if appErr := s.requireArtwork(); appErr != nil {
		return Failure(appErr), nil, nil
	}
	data, mime, ok := s.artwork.service.Preview(in.PreviewToken)
	if !ok {
		return Failure(app.NewAppError(app.ErrNotFound, "preview not found")), nil, nil
	}
	return artworkImageResult(data, mime), nil, nil
}

func (s *Server) handleGetArtworkImage(ctx context.Context, _ *mcpsdk.CallToolRequest, in getArtworkImageInput) (*mcpsdk.CallToolResult, any, error) {
	if appErr := s.requireArtwork(); appErr != nil {
		return Failure(appErr), nil, nil
	}
	if _, err := strconv.Atoi(in.ArtworkID); err == nil {
		return Failure(app.NewAppError(app.ErrInvalidArgument, "invalid artwork id")), nil, nil
	}
	data, mime, err := s.artwork.service.ArtworkImage(ctx, in.ArtworkID)
	if err != nil {
		return Failure(artworkReadError(err)), nil, nil
	}
	return artworkImageResult(data, mime), nil, nil
}

func artworkImageResult(data []byte, mime string) *mcpsdk.CallToolResult {
	if mime == "" {
		mime = "image/jpeg"
	}
	return &mcpsdk.CallToolResult{
		Content: []mcpsdk.Content{&mcpsdk.ImageContent{Data: data, MIMEType: mime}},
	}
}
