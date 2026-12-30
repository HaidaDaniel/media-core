package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/HaidaDaniel/media-core/internal/store"
)

type ReadingAnchor = store.ReadingAnchor
type ReadingStatus = store.ReadingStatus
type AnchorScope = store.AnchorScope
type AnchorUpdate = store.AnchorUpdate

type SaveAnchorRequest struct {
	RequestID string `json:"request_id"`
	AnchorUpdate
}

func anchorError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, sql.ErrNoRows):
		return NewAppError(ErrNotFound, "book not found")
	case errors.Is(err, store.ErrAnchorChanged), errors.Is(err, store.ErrAnchorBackward), errors.Is(err, store.ErrAnchorRelocate):
		return NewAppError(ErrRevisionConflict, err.Error())
	case errors.Is(err, store.ErrUndoReplay):
		return NewAppError(ErrConflict, "request ID already used")
	default:
		return mapStoreError(err, MutationBase{})
	}
}

func (s *Service) ReadingStatus(ctx context.Context, id string, scope *AnchorScope) (ReadingStatus, error) {
	if id == "" || scope != nil && (scope.Provider == "" || scope.SourceID == "" || scope.Selection < 0) {
		return ReadingStatus{}, NewAppError(ErrInvalidArgument, "invalid anchor scope")
	}
	status, err := s.db.ReadingStatus(ctx, id, scope)
	return status, anchorError(err)
}

// Check offsets in decoded Unicode code points. CRLF counts as one break,
// and empty lines occupy a paragraph just as they do in the web renderer.
func (s *Service) verifyAnchor(ctx context.Context, id string, a ReadingAnchor) error {
	if a.Chapter < 1 || a.Paragraph < 0 || a.Offset < 0 || a.ChapterKey == "" || a.TextSHA256 == "" || a.Selection < 0 ||
		(a.Selection == 0 && (a.Language != "" || a.VersionID != "")) || (a.Selection != 0 && (a.Language == "" || a.VersionID == "")) {
		return NewAppError(ErrInvalidArgument, "invalid reading anchor")
	}
	page, err := s.ReadChapterForReader(ctx, id, a.Provider, a.SourceID, a.ContentRevision, a.Chapter, 1, a.Language, a.Selection)
	if err != nil {
		return err
	}
	if page.ChapterKey != a.ChapterKey {
		return NewAppError(ErrInvalidArgument, "chapter key mismatch")
	}
	digest := page.SourceSHA256
	if a.Selection != 0 {
		p := page.Translation
		if p == nil || p.ReaderPublication == nil || p.VersionID != a.VersionID || p.Selection != a.Selection || p.Status != "selected" && p.Status != "historical" {
			return store.ErrAnchorRelocate
		}
		digest = p.BlobSHA256
	}
	if digest != a.TextSHA256 {
		return store.ErrAnchorRelocate
	}
	if !utf8.ValidString(page.Text) {
		return NewAppError(ErrStorageError, "invalid chapter text")
	}
	rest := page.Text
	for i := 0; ; i++ {
		n := strings.IndexAny(rest, "\r\n")
		if i == a.Paragraph {
			if n >= 0 {
				rest = rest[:n]
			}
			if a.Offset <= utf8.RuneCountInString(rest) {
				return nil
			}
			break
		}
		if n < 0 {
			break
		}
		cr := rest[n] == '\r'
		rest = rest[n+1:]
		if cr {
			rest = strings.TrimPrefix(rest, "\n")
		}
	}
	return NewAppError(ErrInvalidArgument, "paragraph or character offset out of bounds")
}

func (s *Service) SaveReadingAnchor(ctx context.Context, id string, req SaveAnchorRequest, actor Actor) (ReadingStatus, error) {
	var out ReadingStatus
	if strings.TrimSpace(req.RequestID) == "" || len(req.RequestID) > 128 || actor.Principal == "" || id == "" || req.ExpectedRevision == nil || *req.ExpectedRevision < 0 || req.Complete != (req.EditionRevision != nil) || req.Relocate && (req.Anchor.Paragraph != 0 || req.Anchor.Offset != 0) {
		return out, NewAppError(ErrInvalidArgument, "request ID, expected revisions and a valid position are required")
	}
	j := store.JournalInput{Operation: "reading_anchor", Actor: actor.Principal, Origin: string(actor.Origin), Identity: actor.Identity, RequestID: req.RequestID, RequestHash: payloadHash(struct {
		Edition string
		Request SaveAnchorRequest
	}{id, req})}
	if entry, err := s.db.LookupJournal(ctx, req.RequestID); err != nil {
		return out, anchorError(err)
	} else if entry != nil {
		if entry.Operation != j.Operation || entry.Actor != j.Actor || entry.RequestHash != j.RequestHash {
			return out, anchorError(store.ErrUndoReplay)
		}
		if json.Unmarshal([]byte(entry.ResultJSON), &out) != nil {
			return out, NewAppError(ErrStorageError, "invalid saved receipt")
		}
		return out, nil
	}
	if err := s.verifyAnchor(ctx, id, req.Anchor); err != nil {
		if errors.Is(err, store.ErrAnchorRelocate) {
			return out, anchorError(err)
		}
		return out, err
	}
	out, err := s.db.SaveReadingAnchor(ctx, s.now(), id, req.AnchorUpdate, j)
	return out, anchorError(err)
}
