package query

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"pricemon/internal/pricemon/repository/db"
)

type Platform struct {
	ID   int64
	Name string
}

type Deal struct {
	ItemID       int64
	ItemName     string
	BuyPlatform  Platform
	SellPlatform Platform
	BuyPrice     int64
	SellPrice    int64
	ActualAt     time.Time
}

type Page struct {
	Limit  int32
	Offset int32
}

type Reader struct {
	queries *db.Queries
}

func NewReader(pool *pgxpool.Pool) *Reader {
	return &Reader{queries: db.New(pool)}
}

func (r *Reader) Deals(ctx context.Context, page Page) ([]Deal, error) {
	rows, err := r.queries.ListDealsPage(ctx, db.ListDealsPageParams{
		PageLimit:  page.Limit,
		PageOffset: page.Offset,
	})
	if err != nil {
		return nil, fmt.Errorf("list deals page: %w", err)
	}

	deals := make([]Deal, 0, len(rows))
	for _, row := range rows {
		deals = append(deals, Deal{
			ItemID:       row.ItemID,
			ItemName:     row.ItemName,
			BuyPlatform:  Platform{ID: row.BuyPlatformID, Name: row.BuyPlatformName},
			SellPlatform: Platform{ID: row.SellPlatformID, Name: row.SellPlatformName},
			BuyPrice:     row.BuyPrice,
			SellPrice:    row.SellPrice,
			ActualAt:     row.ActualAt.Time,
		})
	}

	return deals, nil
}
