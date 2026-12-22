package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"pricemon/internal/repository/postgres/db"
)

// DealPlatform содержит данные площадки для отображения сделки.
type DealPlatform struct {
	ID   uuid.UUID
	Name string
}

// Deal содержит данные сохраненной сделки для отображения.
type Deal struct {
	ItemID       int64
	ItemName     string
	ItemSKU      string
	BuyPlatform  DealPlatform
	SellPlatform DealPlatform
	BuyPrice     int64
	SellPrice    int64
	ActualAt     time.Time
}

// Page определяет количество и смещение возвращаемых записей.
type Page struct {
	Limit  int32
	Offset int32
}

// Reader выполняет запросы сохраненных сделок к PostgreSQL.
type Reader struct {
	queries *db.Queries
}

// NewReader создает средство чтения сделок с пулом подключений.
func NewReader(pool *pgxpool.Pool) *Reader {
	return &Reader{queries: db.New(pool)}
}

// Deals возвращает страницу сделок, упорядоченных по убыванию прибыли.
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
			ItemSKU:      row.ItemSku,
			BuyPlatform:  DealPlatform{ID: row.BuyPlatformID, Name: row.BuyPlatformName},
			SellPlatform: DealPlatform{ID: row.SellPlatformID, Name: row.SellPlatformName},
			BuyPrice:     row.BuyPrice,
			SellPrice:    row.SellPrice,
			ActualAt:     row.ActualAt.Time,
		})
	}

	return deals, nil
}
