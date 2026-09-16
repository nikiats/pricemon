package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"pricemon/internal/web/repository/db"
)

func (r *UserRepository) RevokeToken(ctx context.Context, id string, expiresAt time.Time) error {
	tokenID, err := uuid.Parse(id)
	if err != nil {
		return ErrNotFound
	}

	err = r.q.RevokeToken(ctx, db.RevokeTokenParams{
		ID:        tokenID,
		ExpiresAt: pgtype.Timestamptz{Time: expiresAt, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("revoke token: %w", err)
	}

	if err := r.q.DeleteExpiredRevocations(ctx); err != nil {
		return fmt.Errorf("delete expired revocations: %w", err)
	}

	return nil
}

func (r *UserRepository) IsTokenRevoked(ctx context.Context, id string) (bool, error) {
	tokenID, err := uuid.Parse(id)
	if err != nil {
		return true, nil
	}

	revoked, err := r.q.IsTokenRevoked(ctx, tokenID)
	if err != nil {
		return false, fmt.Errorf("is token revoked: %w", err)
	}

	return revoked, nil
}
