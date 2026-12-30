package mcp

import (
	"context"
	"strings"

	"github.com/HaidaDaniel/media-core/internal/app"
	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/library"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type draftInput struct {
	app.CreateTranslationRequest
	Confirm bool `json:"confirm"`
}
type translationImport struct {
	EditionID string                        `json:"edition_id"`
	Provider  string                        `json:"provider"`
	SourceID  string                        `json:"source_id"`
	Revision  string                        `json:"source_revision"`
	Language  string                        `json:"language"`
	Chapters  []app.BrowserTranslationInput `json:"chapters,omitempty"`
	Choice    string                        `json:"choice,omitempty"`
	Override  bool                          `json:"override_duplicates,omitempty"`
	Confirm   bool                          `json:"confirm"`
}
type draftResult struct {
	library.TranslationVersion
	Progress       library.TranslationProgress `json:"progress"`
	Unmatched      []int                       `json:"unmatched"`
	UnmatchedCount int                         `json:"unmatched_count"`
}

func init() { trackTools("create_translation_draft", "import_translation") }

func registerTranslations(s *Server) {
	addBoundedWrite(s, &sdk.Tool{Name: "create_translation_draft", Description: "Confirm a draft with edition, language, internal source_id, exact source_revision and stable translator_run_id. Same run retries safely. Does not run translation or publish.", Annotations: appendAnnotations()}, func(ctx context.Context, in draftInput) (draftResult, error) {
		if !in.Confirm || in.SourceID == "" || strings.TrimSpace(in.Language) == "" || strings.TrimSpace(in.TranslatorRunID) == "" {
			return draftResult{}, app.NewAppError(app.ErrInvalidArgument, "explicit source, language, run and confirmation required")
		}
		v, err := s.Service().CreateLibraryTranslation(ctx, in.CreateTranslationRequest)
		return s.draftResult(ctx, v, err)
	})
	addBoundedWrite(s, &sdk.Tool{Name: "import_translation", Description: "Confirm an imported draft against an explicit provider, external source_id, edition, revision and language. Supply numbered chapters OR a preview_inbox translation choice. Imported chapter alignment stays unverified. No publication.", Annotations: appendAnnotations()}, s.importTranslation)
}

func (s *Server) importTranslation(ctx context.Context, in translationImport) (draftResult, error) {
	bad := app.NewAppError(app.ErrInvalidArgument, "confirm a translation choice or numbered chapters")
	if !in.Confirm || strings.TrimSpace(in.Language) == "" || (in.Choice == "") == (len(in.Chapters) == 0) || in.Choice == "" && in.Override {
		return draftResult{}, bad
	}
	req := app.BrowserImportExternalTranslationRequest{EditionID: in.EditionID, Provider: in.Provider, SourceID: in.SourceID, Language: in.Language, SourceRevision: in.Revision, Chapters: in.Chapters}
	if in.Choice != "" {
		selected, ok := s.inbox.get(domain.ChangeFrom(ctx).Actor, in.Choice)
		if !ok || selected.translation != in.Language {
			return draftResult{}, app.NewAppError(app.ErrRevisionConflict, "review this translation again")
		}
		name, err := s.Service().BrowserInboxName(ctx, "", &selected.handle)
		if err != nil {
			return draftResult{}, err
		}
		if name != selected.request.Name {
			return draftResult{}, bad
		}
		selected.request.OverrideDuplicates = in.Override
		req.Staged = &selected.request
	} else {
		for _, c := range in.Chapters {
			if c.Number < 1 || strings.TrimSpace(c.Text) == "" {
				return draftResult{}, bad
			}
		}
	}
	v, err := s.Service().BrowserImportExternalTranslation(ctx, req)
	return s.draftResult(ctx, v, err)
}

func (s *Server) draftResult(ctx context.Context, v library.TranslationVersion, err error) (draftResult, error) {
	if err != nil {
		return draftResult{}, err
	}
	d, err := s.Service().LibraryTranslation(ctx, v.EditionID, v.ID)
	if err != nil {
		return draftResult{}, err
	}
	out := draftResult{TranslationVersion: d.TranslationVersion, Progress: d.Progress, Unmatched: []int{}}
	// An imported chapter has no verified source digest. Matching numbers
	// alone cannot establish correspondence.
	for _, c := range d.Chapters {
		if c.SourceSHA256 == "" {
			out.UnmatchedCount++
			if len(out.Unmatched) < 128 {
				out.Unmatched = append(out.Unmatched, c.Number)
			}
		}
	}
	return out, nil
}
