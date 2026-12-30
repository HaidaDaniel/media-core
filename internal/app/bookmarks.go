package app

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/HaidaDaniel/media-core/internal/store"
)

type BookmarkRequest struct {
	RequestID        string         `json:"request_id"`
	ExpectedRevision *int64         `json:"expected_revision"`
	Name             string         `json:"name,omitempty"`
	Anchor           *ReadingAnchor `json:"anchor,omitempty"`
	RemoveID         string         `json:"remove_id,omitempty"`
}

func (s *Service) ListBookmarks(ctx context.Context, id string) (store.BookmarkList, error) {
	list, err := s.db.ListBookmarks(ctx, id)
	return list, anchorError(err)
}

func (s *Service) ChangeBookmark(ctx context.Context, id string, r BookmarkRequest, actor Actor) (store.BookmarkReceipt, error) {
	var receipt store.BookmarkReceipt
	if id == "" || actor.Principal == "" || strings.TrimSpace(r.RequestID) == "" || len(r.RequestID) > 128 || r.ExpectedRevision == nil || *r.ExpectedRevision < 0 {
		return receipt, NewAppError(ErrInvalidArgument, "edition, request ID and bookmark revision required")
	}
	b := store.Bookmark{ID: r.RemoveID, Name: strings.TrimSpace(r.Name)}
	if b.ID != "" {
		if !timelineUUID.MatchString(b.ID) || r.Name != "" || r.Anchor != nil {
			return receipt, NewAppError(ErrInvalidArgument, "remove only by bookmark ID")
		}
	} else {
		if r.Anchor == nil || b.Name == "" || !utf8.ValidString(b.Name) || utf8.RuneCountInString(b.Name) > 100 || strings.IndexFunc(b.Name, unicode.IsControl) >= 0 {
			return receipt, NewAppError(ErrInvalidArgument, "a position and a label of 1 to 100 characters are required")
		}
		b.Anchor = *r.Anchor
	}
	j := store.JournalInput{Operation: "bookmark", Actor: actor.Principal, Origin: string(actor.Origin), Identity: actor.Identity, RequestID: r.RequestID, RequestHash: payloadHash(struct {
		Edition string
		Request BookmarkRequest
	}{id, r})}
	if entry, err := s.db.LookupJournal(ctx, r.RequestID); err != nil {
		return receipt, anchorError(err)
	} else if entry != nil {
		if entry.Operation != j.Operation || entry.Actor != j.Actor || entry.RequestHash != j.RequestHash {
			return receipt, anchorError(store.ErrUndoReplay)
		}
		if json.Unmarshal([]byte(entry.ResultJSON), &receipt) != nil {
			return receipt, NewAppError(ErrStorageError, "invalid bookmark receipt")
		}
		return receipt, nil
	}
	if r.Anchor != nil {
		if err := s.verifyAnchor(ctx, id, b.Anchor); err != nil {
			if errors.Is(err, store.ErrAnchorRelocate) {
				return receipt, anchorError(err)
			}
			return receipt, err
		}
	}
	receipt, err := s.db.ChangeBookmark(ctx, s.now(), id, *r.ExpectedRevision, b, j)
	if errors.Is(err, store.ErrBookmarkLimit) {
		return receipt, NewAppError(ErrInvalidArgument, "at most 64 active bookmarks per edition")
	}
	if errors.Is(err, store.ErrAnchorChanged) {
		return receipt, NewAppError(ErrRevisionConflict, "bookmark list changed")
	}
	return receipt, anchorError(err)
}
