package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	model "pricemon/internal/domain"
	"pricemon/internal/repository/postgres/db"
)

// SaveBestDeal сохраняет лучшую сделку по предмету.
// Возвращает true, если запись была создана или изменилась.
func (r *Repository) SaveBestDeal(ctx context.Context, deal model.Deal) (bool, error) {
	affected, err := r.q(ctx).UpsertBestDeal(ctx, db.UpsertBestDealParams{
		ItemID:         deal.Item.ID,
		BuyPlatformID:  deal.BuyPlatform.ID,
		SellPlatformID: deal.SellPlatform.ID,
		BuyPrice:       deal.BuyPrice,
		SellPrice:      deal.SellPrice,
		ActualAt:       pgtype.Timestamptz{Time: deal.ActualAt, Valid: true},
	})
	if err != nil {
		return false, fmt.Errorf("upsert best deal: %w", err)
	}

	return affected > 0, nil
}

// DeleteBestDeal удаляет сохраненную лучшую сделку по предмету.
func (r *Repository) DeleteBestDeal(ctx context.Context, itemID int64) error {
	if err := r.q(ctx).DeleteBestDeal(ctx, itemID); err != nil {
		return fmt.Errorf("delete best deal: %w", err)
	}

	return nil
}
