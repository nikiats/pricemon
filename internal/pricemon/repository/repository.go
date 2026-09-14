package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"pricemon/internal/pricemon/model"
	"pricemon/internal/pricemon/repository/db"
)

var (
	ErrDuplicate  = errors.New("duplicate")
	ErrNotFound   = errors.New("not found")
	ErrNoRelation = errors.New("referenced row does not exist")
)

type Repository struct {
	pool    *pgxpool.Pool
	queries *db.Queries
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool, queries: db.New(pool)}
}

func (r *Repository) tx(ctx context.Context, fn func(*db.Queries) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(r.queries.WithTx(tx)); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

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
		return fmt.Errorf("repository error: %w", err)
	}
}

func refreshBestDeal(ctx context.Context, q *db.Queries, itemID int64) (model.Deal, bool, error) {
	name, err := q.LockItem(ctx, itemID)
	if err != nil {
		return model.Deal{}, false, fmt.Errorf("lock item: %w", err)
	}

	rows, err := q.ListOffersOfItem(ctx, itemID)
	if err != nil {
		return model.Deal{}, false, fmt.Errorf("list offers of item: %w", err)
	}

	offers := make([]model.PlatformOffer, 0, len(rows))
	for _, row := range rows {
		offers = append(offers, model.PlatformOffer{
			Platform:  model.Platform{ID: row.PlatformID, Name: row.PlatformName},
			Side:      model.Side(row.Side),
			Price:     row.Price,
			UpdatedAt: row.UpdatedAt.Time,
		})
	}

	deal, found := model.FindBestDeal(model.Item{ID: itemID, Name: name}, offers)
	if !found {
		if err := q.DeleteBestDeal(ctx, itemID); err != nil {
			return model.Deal{}, false, fmt.Errorf("delete best deal: %w", err)
		}
		return model.Deal{}, false, nil
	}

	affected, err := q.UpsertBestDeal(ctx, db.UpsertBestDealParams{
		ItemID:         deal.Item.ID,
		BuyPlatformID:  deal.BuyPlatform.ID,
		SellPlatformID: deal.SellPlatform.ID,
		BuyPrice:       deal.BuyPrice,
		SellPrice:      deal.SellPrice,
		ActualAt:       pgtype.Timestamptz{Time: deal.ActualAt, Valid: true},
	})
	if err != nil {
		return model.Deal{}, false, fmt.Errorf("upsert best deal: %w", err)
	}

	return deal, affected > 0, nil
}
