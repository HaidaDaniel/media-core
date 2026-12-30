package app

import (
	"context"
	"github.com/HaidaDaniel/media-core/internal/store"
)

func (s *Service) AuthenticateClient(ctx context.Context, token string) (store.ClientProfile, error) {
	return s.db.AuthenticateClient(ctx, token)
}
