package service

import (
	"context"
	"fmt"

	"pricemon/internal/web/model"
)

func (s *Service) AuthorizeToken(ctx context.Context, token string) (model.Principal, error) {
	principal, err := s.parseToken(token)
	if err != nil {
		return model.Principal{}, ErrInvalidToken
	}

	revoked, err := s.users.IsTokenRevoked(ctx, principal.TokenID)
	if err != nil {
		return model.Principal{}, fmt.Errorf("check revocation: %w", err)
	}
	if revoked {
		return model.Principal{}, ErrInvalidToken
	}

	return principal, nil
}

func (s *Service) RevokeToken(ctx context.Context, principal model.Principal) error {
	if err := s.users.RevokeToken(ctx, principal.TokenID, principal.ExpiresAt); err != nil {
		return fmt.Errorf("revoke token: %w", err)
	}

	return nil
}
