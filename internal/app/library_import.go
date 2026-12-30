// Browser-session passthrough for the extended manual import (task 0099):
// inbox preview and imported external translations. The library owns
// preview binding. The transport enforces session, Origin and CSRF checks
// (ADR-0025).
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

// BrowserPreviewBoundInbox inspects a staged entry for one explicit target.
func (s *Service) BrowserPreviewBoundInbox(ctx context.Context, name, provider, id string) (library.BoundInboxPreview, error) {
	st, err := s.libraryStore()
	if err != nil {
		return library.BoundInboxPreview{}, err
	}
	preview, err := st.PreviewBoundInbox(ctx, name, provider, id)
	if err != nil {
		return library.BoundInboxPreview{}, mapLibraryError(err)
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
		SourceRevision: req.SourceRevision, Language: req.Language, Chapters: chapters, Staged: req.Staged,
	})
	if err != nil {
		return version, mapLibraryError(err)
	}
	return version, nil
}

// BrowserImportExternalTranslationRequest is the wire shape of one imported
// external translation binding.
type BrowserImportExternalTranslationRequest struct {
	Staged         *library.InboxImportRequest `json:"-"`
	EditionID      string                      `json:"edition_id"`
	Provider       string                      `json:"provider"`
	SourceID       string                      `json:"source_id"`
	SourceRevision string                      `json:"source_revision"`
	Language       string                      `json:"language"`
	Chapters       []BrowserTranslationInput   `json:"chapters"`
}

// BrowserTranslationInput is one translated chapter in a wire request.
type BrowserTranslationInput struct {
	Number int    `json:"number"`
	Text   string `json:"text"`
}

// BrowserInbox lists only entries eligible for explicit session inspection.
func (s *Service) BrowserInbox(ctx context.Context) (library.InboxListing, error) {
	st, err := s.libraryStore()
	if err != nil {
		return library.InboxListing{}, err
	}
	list, err := st.ListInbox(ctx)
	if err != nil {
		return library.InboxListing{}, mapLibraryError(err)
	}
	return list, nil
}

// BrowserInboxName preserves explicit name-based clients. The picker uses
// only an opaque handle, with a new lookup for each preview or import.
func (s *Service) BrowserInboxName(ctx context.Context, name string, handle *string) (string, error) {
	if handle == nil {
		return name, nil
	}
	if name != "" {
		return "", NewAppError(ErrInvalidArgument, "choose a name or a staged entry, not both")
	}
	st, err := s.libraryStore()
	if err != nil {
		return "", err
	}
	selected, err := st.PickInboxEntry(ctx, *handle)
	if err != nil {
		mapped := mapLibraryError(err)
		if mapped.Code == ErrRevisionConflict {
			return "", NewAppError(ErrRevisionConflict, "This staged item changed or is no longer listed. Refresh the inbox.")
		}
		return "", mapped
	}
	return selected, nil
}

func (s *Service) BookDestination(ctx context.Context, work, edition string) (library.BookDestination, error) {
	st, err := s.libraryStore()
	if err != nil {
		return library.BookDestination{}, err
	}
	d, err := st.BookDestination(ctx, work, edition)
	if err != nil {
		return d, mapLibraryError(err)
	}
	return d, nil
}

func (s *Service) BindBookSource(ctx context.Context, work string, req BindSourceRequest) (library.Source, error) {
	st, err := s.libraryStore()
	if err != nil {
		return library.Source{}, err
	}
	d, err := st.BookDestination(ctx, work, req.EditionID)
	if err != nil {
		return library.Source{}, mapLibraryError(err)
	}
	src, err := st.BindBookSource(ctx, d, req.Provider, req.SourceID, req.Language, req.Title)
	if err != nil {
		return library.Source{}, mapLibraryError(err)
	}
	return src, nil
}
