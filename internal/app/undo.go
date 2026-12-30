package app

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"

	"github.com/HaidaDaniel/media-core/internal/artwork"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
)

type UndoRequest struct {
	MutationBase
	Target  store.UndoTarget `json:"target"`
	Confirm bool             `json:"confirm"`
}

func undoError(err error, base MutationBase) error {
	var reason string
	var unavailable store.UndoUnavailable
	switch {
	case err == nil:
		return nil
	case errors.Is(err, sql.ErrNoRows):
		return NewAppError(ErrNotFound, "change not found")
	case errors.Is(err, store.ErrUndoStale):
		reason = "stale"
	case errors.Is(err, store.ErrUndoReversed):
		reason = "already_reversed"
	case errors.As(err, &unavailable):
		reason = string(unavailable)
	case errors.Is(err, store.ErrUndoUnsupported):
		reason = "unsupported"
	case errors.Is(err, store.ErrUndoReplay):
		reason = "request_conflict"
	default:
		return mapStoreError(err, base)
	}
	e := NewAppError(ErrConflict, "cannot reverse change")
	e.Details = map[string]any{"reason": reason}
	var image store.PriorImageUnavailable
	if errors.As(err, &image) {
		e.Details["picker_path"] = image.PickerPath
	}
	e.RequestID, e.Actor = base.RequestID, base.Actor.Principal
	return e
}

func (s *Service) PreviewUndo(ctx context.Context, seq int64) (store.UndoPreview, error) {
	if seq <= 0 {
		return store.UndoPreview{}, NewAppError(ErrInvalidArgument, "expected positive sequence")
	}
	preview, err := s.db.PreviewUndo(s.undoContext(ctx), seq)
	return preview, undoError(err, MutationBase{})
}

func (s *Service) ApplyUndo(ctx context.Context, r UndoRequest) (store.UndoReceipt, error) {
	if err := requireMutationBase(r.MutationBase); err != nil {
		return store.UndoReceipt{}, invalidArgument(err.Error(), r.MutationBase)
	}
	if !r.Confirm || r.Target.Seq <= 0 || r.Target.WorkID == "" || r.ExpectedRevision == nil || *r.ExpectedRevision != r.Target.Revision {
		return store.UndoReceipt{}, invalidArgument("confirmation and matching target revision required", r.MutationBase)
	}
	hash := payloadHash(struct {
		Actor   string
		Request UndoRequest
	}{domain.ChangeFrom(ctx).Actor, r})
	receipt, err := s.db.ApplyUndo(s.undoContext(ctx), s.now(), r.Target, store.JournalInput{RequestID: r.RequestID, Operation: "undo_change", RequestHash: hash, Actor: r.Actor.Principal, Origin: string(r.Actor.Origin), Identity: r.Actor.Identity})
	return receipt, undoError(err, r.MutationBase)
}

// Runtime and MCP configure the same state directory and cache bounds.
// Keep the store independent of the image provider service.
func (s *Service) undoContext(ctx context.Context) context.Context {
	if s.artworkServing {
		c, err := artwork.NewCache(filepath.Dir(s.db.Path()), artwork.DefaultMaxCacheBytes, artwork.DefaultMaxImageBytes)
		if err == nil {
			return store.WithUndoArtwork(ctx, c)
		}
	}
	return ctx
}
