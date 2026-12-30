package app

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
)

type EditPreview struct {
	store.EditPlan
	Token   string `json:"token,omitempty"`
	Expires int64  `json:"expires,omitempty"`
}

type ConfirmEditRequest struct {
	Intent    store.EditIntent `json:"intent"`
	Token     string           `json:"token"`
	Confirm   bool             `json:"confirm"`
	RequestID string           `json:"request_id"`
}

func (s *Service) editToken(actor string, in store.EditIntent, plan store.EditPlan, expires int64) string {
	mac := hmac.New(sha256.New, []byte(s.bookKey))
	_ = json.NewEncoder(mac).Encode([]any{"edit-plan-v1", actor, in.Operation(), in, plan, expires})
	return strconv.FormatInt(expires, 10) + "." + hex.EncodeToString(mac.Sum(nil))
}

func (s *Service) PreviewEdits(ctx context.Context, in store.EditIntent) (EditPreview, error) {
	actor := domain.ChangeFrom(ctx).Actor
	if actor == "unknown" || s.bookKey == "" {
		return EditPreview{}, NewAppError(ErrForbidden, "authenticated session required")
	}
	if in.Operation() == "" {
		return EditPreview{}, NewAppError(ErrInvalidArgument, "choose one change, one group or 1-16 valid personal edits")
	}
	p, err := s.db.PreviewEdits(s.undoContext(ctx), s.now(), in)
	if err != nil {
		return EditPreview{}, editError(err, MutationBase{})
	}
	if len(p.Blocked) > 0 {
		return EditPreview{EditPlan: p}, nil
	}
	expires := s.now().Add(5 * time.Minute).Unix()
	return EditPreview{EditPlan: p, Token: s.editToken(actor, in, p, expires), Expires: expires}, nil
}

func editError(err error, base MutationBase) error {
	if errors.Is(err, store.ErrRevisionMismatch) {
		err = store.ErrUndoStale
	}
	return undoError(err, base)
}

func (s *Service) ConfirmEdits(ctx context.Context, r ConfirmEditRequest) (store.EditReceipt, error) {
	caller := domain.ChangeFrom(ctx)
	if caller.Actor == "unknown" || s.bookKey == "" {
		return store.EditReceipt{}, NewAppError(ErrForbidden, "authenticated session required")
	}
	base := MutationBase{RequestID: r.RequestID, Actor: Actor{Principal: caller.Actor}}
	if r.Intent.Operation() == "" || !r.Confirm || len(r.Token) > 128 || r.Token == "" || strings.TrimSpace(r.RequestID) == "" || len(r.RequestID) > 128 {
		return store.EditReceipt{}, invalidArgument("valid edits, preview token, request_id and explicit confirmation required", base)
	}
	j := store.JournalInput{Operation: r.Intent.Operation(), RequestID: r.RequestID, RequestHash: payloadHash([]any{caller.Actor, r}), Actor: caller.Actor, Origin: caller.Origin}
	// Replays are resolved in the transaction before checking expiry or
	// rebuilding the preview. A new process may still recover a lost reply.
	receipt, err := s.db.ConfirmEdits(s.undoContext(ctx), s.now(), r.Intent, j, func(plan store.EditPlan) error {
		stamp, _, _ := strings.Cut(r.Token, ".")
		expires, err := strconv.ParseInt(stamp, 10, 64)
		if err != nil || !hmac.Equal([]byte(r.Token), []byte(s.editToken(caller.Actor, r.Intent, plan, expires))) {
			return store.ErrUndoStale
		}
		if s.now().Unix() >= expires {
			return store.UndoUnavailable("expired")
		}
		return nil
	})
	return receipt, editError(err, base)
}
