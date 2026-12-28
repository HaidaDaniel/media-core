package app

import (
	"context"
	"errors"
	"slices"

	"github.com/HaidaDaniel/media-core/internal/library"
)

type ReaderEntry struct {
	Number int    `json:"number"`
	Title  string `json:"title,omitempty"`
}

type ReaderPage struct {
	EditionID    string                 `json:"edition_id"`
	Source       library.SourceIdentity `json:"source"`
	Revision     string                 `json:"revision"`
	Page         int                    `json:"page"`
	Limit        int                    `json:"limit"`
	Total        int                    `json:"total"`
	TOC          []ReaderEntry          `json:"toc"`
	Chapter      int                    `json:"chapter,omitempty"`
	Previous     int                    `json:"previous,omitempty"`
	Next         int                    `json:"next,omitempty"`
	Text         string                 `json:"text,omitempty"`
	SourceSHA256 string                 `json:"source_sha256,omitempty"`
}

// ReadOriginal returns either a TOC page or a chapter and its surrounding
// page. A new current revision cannot redirect a pinned link or its neighbours.
func (s *Service) ReadOriginal(ctx context.Context, edition, provider, external, revision string, number, page, limit int) (ReaderPage, error) {
	if number < 0 || page < 0 || number > 0 && page > 0 || limit < 1 || limit > 100 {
		return ReaderPage{}, NewAppError(ErrInvalidArgument, "invalid reader selection")
	}
	chapters, text, err := s.libraryMount.OriginalSnapshot(ctx, s.db.DB(), s.libraryRoot, edition, provider, external, revision, number)
	if errors.Is(err, library.ErrInvalidInput) {
		return ReaderPage{}, NewAppError(ErrInvalidArgument, "invalid reader identity")
	}
	if errors.Is(err, library.ErrRevisionNotFound) {
		return ReaderPage{}, mapLibraryError(err)
	}
	if err != nil {
		return ReaderPage{}, NewAppError(ErrStorageError, "original unavailable or integrity check failed")
	}
	p := ReaderPage{
		EditionID: edition, Source: library.SourceIdentity{Provider: provider, ID: external},
		Revision: revision, Page: max(1, page), Limit: limit, Total: len(chapters), TOC: []ReaderEntry{},
	}
	if number > 0 {
		idx := slices.IndexFunc(chapters, func(c library.Chapter) bool { return c.Number == number })
		if idx < 0 {
			return ReaderPage{}, mapLibraryError(library.ErrRevisionNotFound)
		}
		p.Chapter, p.Text, p.SourceSHA256 = number, string(text), chapters[idx].SourceSHA256
		p.Page = idx/limit + 1
		if idx > 0 {
			p.Previous = chapters[idx-1].Number
		}
		if idx+1 < len(chapters) {
			p.Next = chapters[idx+1].Number
		}
	}
	if p.Page > max(1, (p.Total+limit-1)/limit) {
		return ReaderPage{}, NewAppError(ErrNotFound, "no such contents page")
	}
	start := (p.Page - 1) * limit
	for _, c := range chapters[start:min(start+limit, p.Total)] {
		title := c.Title
		if len(title) > 1024 {
			title = string([]rune(title)[:256]) + "…"
		}
		p.TOC = append(p.TOC, ReaderEntry{Number: c.Number, Title: title})
	}
	return p, nil
}
