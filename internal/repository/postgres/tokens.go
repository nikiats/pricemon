package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"pricemon/internal/repository/postgres/db"
)

// RevokeToken сохраняет ID отозванного токена и удаляет истекшие записи об отзывах.
func (r *Repository) RevokeToken(ctx context.Context, id string, expiresAt time.Time) error {
	tokenID, err := uuid.Parse(id)
	if err != nil {
		return ErrNotFound
	}

	err = r.q(ctx).RevokeToken(ctx, db.RevokeTokenParams{
		ID:        tokenID,
		ExpiresAt: pgtype.Timestamptz{Time: expiresAt, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("revoke token: %w", err)
	}

	if err := r.q(ctx).DeleteExpiredRevocations(ctx); err != nil {
		return fmt.Errorf("delete expired revocations: %w", err)
	}

	return nil
}

// IsTokenRevoked проверяет, был ли отозван токен с указанным ID.
func (r *Repository) IsTokenRevoked(ctx context.Context, id string) (bool, error) {
	tokenID, err := uuid.Parse(id)
	if err != nil {
		return true, nil
	}

	revoked, err := r.q(ctx).IsTokenRevoked(ctx, tokenID)
	if err != nil {
		return false, fmt.Errorf("is token revoked: %w", err)
	}

	return revoked, nil
}
