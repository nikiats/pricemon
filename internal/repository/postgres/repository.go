package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"pricemon/internal/repository/postgres/db"
)

var (
	ErrDuplicate  = errors.New("duplicate")
	ErrNotFound   = errors.New("not found")
	ErrNoRelation = errors.New("referenced row does not exist")
)

type txKey struct{}

// Repository предоставляет доступ к данным мониторинга и отозванным токенам в PostgreSQL.
type Repository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

// New создает репозиторий с пулом подключений к PostgreSQL.
func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool, queries: db.New(pool)}
}

// WithTx выполняет fn в транзакции и передает ее через контекст.
// Если контекст уже содержит транзакцию, использует ее без создания новой.
// При ошибке fn созданная транзакция откатывается.
func (r *Repository) WithTx(ctx context.Context, fn func(context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return fn(ctx)
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(context.WithValue(ctx, txKey{}, tx)); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

// q возвращает запросы для транзакции из контекста или для пула подключений.
func (r *Repository) q(ctx context.Context) *db.Queries {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return r.queries.WithTx(tx)
	}

	return r.queries
}

// classify преобразует известные ошибки PostgreSQL в ошибки репозитория.
func classify(err error) error {
	var pgErr *pgconn.PgError

	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return ErrNotFound
	case errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation:
		return ErrDuplicate
	case errors.As(err, &pgErr) && pgErr.Code == pgerrcode.ForeignKeyViolation:
		return ErrNoRelation
	default:
		return err
	}
}
