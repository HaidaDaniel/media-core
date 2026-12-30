package app

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/HaidaDaniel/media-core/internal/domain"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func policyError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, store.ErrPolicyDenied):
		return NewAppError(ErrForbidden, "MCP write unavailable. Check your profile, write pause and work locks. Only the web or local owner can lift a lock.")
	case errors.Is(err, store.ErrPolicyStale):
		return NewAppError(ErrConflict, "access changed, refresh the preview")
	case errors.Is(err, store.ErrPolicyInvalid):
		return NewAppError(ErrInvalidArgument, "invalid access change or target")
	case errors.Is(err, store.ErrLocked):
		return NewAppError(ErrConflict, "access changes in progress, retry")
	default:
		return NewAppError(ErrStorageError, "access policy unavailable")
	}
}
func (s *Service) PermitMCP(ctx context.Context, r store.AccessRequest) (func(), error) {
	release, err := s.db.PermitMCP(ctx, r)
	return release, policyError(err)
}
func (s *Service) AccessStatus(ctx context.Context, work string) (store.PolicyState, error) {
	v, err := s.db.Policy(ctx, work)
	return v, policyError(err)
}

type AccessPreview struct {
	Change   store.PolicyChange `json:"change"`
	Actor    string             `json:"actor"`
	Revision int64              `json:"revision"`
	Expires  int64              `json:"expires"`
	Token    string             `json:"token"`
}
type AccessConfirmation struct {
	Preview AccessPreview `json:"preview"`
	Confirm bool          `json:"confirm"`
}

func (s *Service) accessToken(p AccessPreview) string {
	p.Token = ""
	mac := hmac.New(sha256.New, []byte(s.bookKey))
	_ = json.NewEncoder(mac).Encode([]any{"access-v1", p})
	return hex.EncodeToString(mac.Sum(nil))
}
func (s *Service) PreviewAccess(ctx context.Context, c store.PolicyChange) (AccessPreview, error) {
	v, err := s.db.PreviewPolicy(ctx, c)
	if err != nil {
		return AccessPreview{}, policyError(err)
	}
	p := AccessPreview{Actor: v.Actor, Change: c, Revision: v.Revision, Expires: s.now().Add(5 * time.Minute).Unix()}
	p.Token = s.accessToken(p)
	return p, nil
}
func (s *Service) ConfirmAccess(ctx context.Context, r AccessConfirmation) (store.PolicyEvent, error) {
	p := r.Preview
	if !r.Confirm || s.bookKey == "" || p.Actor != domain.ChangeFrom(ctx).Actor || p.Expires <= s.now().Unix() || !hmac.Equal([]byte(p.Token), []byte(s.accessToken(p))) {
		return store.PolicyEvent{}, NewAppError(ErrConflict, "confirm an unchanged, current access preview")
	}
	e, err := s.db.ApplyPolicy(ctx, p.Change, p.Revision)
	return e, policyError(err)
}
