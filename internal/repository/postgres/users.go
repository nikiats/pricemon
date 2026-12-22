package postgres

import (
	"context"
	"fmt"

	"pricemon/internal/domain"
	"pricemon/internal/repository/postgres/db"
)

// ReplaceUsers заменяет учетные записи данными из конфигурации в одной транзакции.
func (r *Repository) ReplaceUsers(ctx context.Context, users []domain.User) error {
	return r.WithTx(ctx, func(ctx context.Context) error {
		if err := r.q(ctx).DeleteUsers(ctx); err != nil {
			return fmt.Errorf("delete users: %w", err)
		}
		for _, user := range users {
			if err := r.q(ctx).CreateUser(ctx, db.CreateUserParams{Login: user.Login, PasswordHash: user.PasswordHash}); err != nil {
				return fmt.Errorf("create user: %w", err)
			}
		}
		return nil
	})
}

// GetUser возвращает учетные данные пользователя по логину.
func (r *Repository) GetUser(ctx context.Context, login string) (domain.User, error) {
	user, err := r.q(ctx).GetUser(ctx, login)
	if err != nil {
		return domain.User{}, fmt.Errorf("get user: %w", classify(err))
	}
	return domain.User{ID: user.ID, Login: user.Login, PasswordHash: user.PasswordHash}, nil
}
