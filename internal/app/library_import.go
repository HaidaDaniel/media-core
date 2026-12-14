// Browser-session passthrough for the extended manual import (task 0099):
// inbox preview and imported external translations. Like BrowserImportInbox
// in contracts.go, these delegate to the same library services as the CLI
// and add no new validation policy; the transport owns only session, Origin
// and CSRF checks (ADR-0025).
package app

import (
	"context"

	"github.com/HaidaDaniel/media-core/internal/library"
)

// BrowserPreviewInboxImport inspects one inbox entry without publishing,
// quarantining or writing anything.
func (s *Service) BrowserPreviewInboxImport(ctx context.Context, name string) (library.InboxPreview, error) {
	st, err := s.libraryStore()
	if err != nil {
		return library.InboxPreview{}, err
	}
	preview, err := st.PreviewInboxImport(ctx, name)
	if err != nil {
		return preview, mapLibraryError(err)
	}
	return preview, nil
}

// BrowserImportExternalTranslation binds one imported external translation
// to an operator-confirmed existing source revision, recorded with origin
// "imported".
func (s *Service) BrowserImportExternalTranslation(ctx context.Context, req BrowserImportExternalTranslationRequest) (library.TranslationVersion, error) {
	st, err := s.libraryStore()
	if err != nil {
		return library.TranslationVersion{}, err
	}
	chapters := make([]library.InputChapter, 0, len(req.Chapters))
	for _, c := range req.Chapters {
		chapters = append(chapters, library.InputChapter{Number: c.Number, Text: []byte(c.Text)})
	}
	version, err := st.ImportExternalTranslation(ctx, library.ImportExternalTranslationRequest{
		EditionID: req.EditionID, Provider: req.Provider, SourceID: req.SourceID,
		SourceRevision: req.SourceRevision, Language: req.Language, Chapters: chapters,
	})
	if err != nil {
		return version, mapLibraryError(err)
	}
	return version, nil
}

// BrowserImportExternalTranslationRequest is the wire shape of one imported
// external translation binding.
type BrowserImportExternalTranslationRequest struct {
	EditionID      string                    `json:"edition_id"`
	Provider       string                    `json:"provider"`
	SourceID       string                    `json:"source_id"`
	SourceRevision string                    `json:"source_revision"`
	Language       string                    `json:"language"`
	Chapters       []BrowserTranslationInput `json:"chapters"`
}

// BrowserTranslationInput is one translated chapter in a wire request.
type BrowserTranslationInput struct {
	Number int    `json:"number"`
	Text   string `json:"text"`
}
