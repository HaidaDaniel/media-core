package app

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/HaidaDaniel/media-core/internal/store"
)

type ProposalRequest struct {
	RequestID string               `json:"request_id"`
	Edits     []store.PersonalEdit `json:"edits"`
}
type ProposalDecision struct {
	Seq     int64  `json:"seq"`
	Version string `json:"version"`
	Action  string `json:"action"`
	Confirm bool   `json:"confirm"`
}

func proposalError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, store.ErrPolicyDenied), errors.Is(err, store.ErrLocked):
		return policyError(err)
	case errors.Is(err, store.ErrPolicyInvalid):
		return NewAppError(ErrInvalidArgument, "invalid proposal or unsupported fields")
	case errors.Is(err, sql.ErrNoRows):
		return NewAppError(ErrNotFound, "proposal not found")
	case errors.Is(err, store.ErrUndoReplay), errors.Is(err, store.ErrUndoStale), errors.Is(err, store.ErrRevisionMismatch):
		return NewAppError(ErrConflict, "proposal or target changed, review current state")
	}
	return editError(err, MutationBase{})
}
func (s *Service) ProposeEdits(ctx context.Context, in ProposalRequest) (store.Proposal, error) {
	if strings.TrimSpace(in.RequestID) == "" || len(in.RequestID) > 128 {
		return store.Proposal{}, NewAppError(ErrInvalidArgument, "request_id required, at most 128 bytes")
	}
	p, err := s.db.ProposeEdits(ctx, s.now, in.Edits, payloadHash(in.RequestID))
	return p, proposalError(err)
}
func (s *Service) ListProposals(ctx context.Context, q store.ProposalQuery) (store.ProposalPage, error) {
	switch q.Status {
	case "", "pending", "rejected", "applied", "expired", "stale":
	default:
		return store.ProposalPage{}, NewAppError(ErrInvalidArgument, "invalid proposal status")
	}
	if q.Before < 0 {
		return store.ProposalPage{}, NewAppError(ErrInvalidArgument, "invalid proposal cursor")
	}
	page, err := s.db.ListProposals(ctx, s.now(), q)
	return page, proposalError(err)
}
func (s *Service) DecideProposal(ctx context.Context, in ProposalDecision) (store.Proposal, error) {
	if !in.Confirm || in.Seq <= 0 || len(in.Version) != 64 {
		return store.Proposal{}, NewAppError(ErrInvalidArgument, "confirm the reviewed proposal and version")
	}
	p, err := s.db.DecideProposal(ctx, s.now, in.Seq, in.Version, in.Action)
	return p, proposalError(err)
}
