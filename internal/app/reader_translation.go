package app

import (
	"context"

	"github.com/HaidaDaniel/media-core/internal/library"
)

type ReaderTranslation struct {
	*library.ReaderPublication
	ChapterKey        string `json:"chapter_key"`
	Status            string `json:"status"`
	OriginalAvailable bool   `json:"original_available"`
}

type ReadableChapter struct {
	ReaderPage
	ChapterKey   string                      `json:"chapter_key"`
	Publications []library.ReaderPublication `json:"publications"`
	More         bool                        `json:"more_publications,omitempty"`
	Translation  *ReaderTranslation          `json:"translation,omitempty"`
}

// ReadChapterForReader with empty language returns the requested original
// plus published choices. A translation request never substitutes original
// text. Stale bytes require an explicit choice and a matching pinned source.
func (s *Service) ReadChapterForReader(ctx context.Context, edition, provider, external, revision string, number, limit int, language string, selection int64) (ReadableChapter, error) {
	var out ReadableChapter
	if limit < 1 || limit > 100 {
		return out, NewAppError(ErrInvalidArgument, "invalid reader limit")
	}
	st, err := s.libraryReadStore()
	if err != nil {
		return out, err
	}
	info, err := st.ResolveReaderSelection(ctx, edition, provider, external, revision, number, language, selection)
	if err != nil {
		return out, mapLibraryError(err)
	}
	out.ChapterKey, out.Publications, out.More = info.Key, info.Choices, info.More
	if info.PinnedSHA == "" {
		if language == "" {
			return ReadableChapter{}, NewAppError(ErrNotFound, "chapter not found")
		}
		if _, _, err = s.libraryMount.OriginalSnapshot(ctx, s.db.DB(), s.libraryRoot, edition, provider, external, revision, 0); err != nil {
			return ReadableChapter{}, mapLibraryError(err)
		}
		out.ReaderPage = ReaderPage{EditionID: edition, Source: library.SourceIdentity{Provider: provider, ID: external}, Revision: revision, Chapter: number, TOC: []ReaderEntry{}}
	} else {
		page, err := s.ReadOriginal(ctx, edition, provider, external, revision, number, 0, limit)
		if err != nil {
			return ReadableChapter{}, err
		}
		if language == "" {
			out.ReaderPage = page
			return out, nil
		}
		page.Text = ""
		out.ReaderPage = page
	}
	meta := &ReaderTranslation{ReaderPublication: info.Selected, ChapterKey: info.Key, OriginalAvailable: info.PinnedSHA != ""}
	out.Translation = meta
	p := info.Selected
	switch {
	case info.CurrentSHA == "":
		meta.Status = "removed"
	case p == nil && info.Pending:
		meta.Status = "pending"
	case p == nil:
		meta.Status = "missing"
	case p.SourceSHA256 != info.PinnedSHA || p.SourceSHA256 != info.CurrentSHA:
		meta.Status = "stale"
	case p.Historical:
		meta.Status = "historical"
	default:
		meta.Status = "selected"
	}
	if p == nil || info.PinnedSHA != p.SourceSHA256 || selection == 0 && meta.Status != "selected" {
		return out, nil
	}
	published, data, err := st.ReadPublishedChapter(ctx, edition, info.SourceID, info.Key, language, p.Selection)
	if err != nil || published.Number != number || published.VersionID != p.VersionID || published.SourceSHA256 != out.SourceSHA256 || published.BlobSHA256 != p.BlobSHA256 {
		return ReadableChapter{}, NewAppError(ErrStorageError, "published chapter unavailable or integrity check failed")
	}
	out.Text = string(data)
	return out, nil
}
