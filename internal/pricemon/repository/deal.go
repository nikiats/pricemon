package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"pricemon/internal/pricemon/model"
	"pricemon/internal/pricemon/repository/db"
)

func (r *Repository) ListDeals(ctx context.Context) ([]model.Deal, error) {
	rows, err := r.q(ctx).ListDeals(ctx)
	if err != nil {
		return nil, fmt.Errorf("list deals: %w", err)
	}

	deals := make([]model.Deal, 0, len(rows))
	for _, row := range rows {
		itemName, err := model.NewName(row.ItemName)
		if err != nil {
			return nil, fmt.Errorf("stored item %d has invalid name %q", row.ItemID, row.ItemName)
		}

		buyName, err := model.NewName(row.BuyPlatformName)
		if err != nil {
			return nil, fmt.Errorf("stored platform %d has invalid name %q", row.BuyPlatformID, row.BuyPlatformName)
		}

		sellName, err := model.NewName(row.SellPlatformName)
		if err != nil {
			return nil, fmt.Errorf("stored platform %d has invalid name %q", row.SellPlatformID, row.SellPlatformName)
		}

		deals = append(deals, model.Deal{
			Item:         model.Item{ID: row.ItemID, Name: itemName},
			BuyPlatform:  model.Platform{ID: row.BuyPlatformID, Name: buyName},
			SellPlatform: model.Platform{ID: row.SellPlatformID, Name: sellName},
			BuyPrice:     row.BuyPrice,
			SellPrice:    row.SellPrice,
			ActualAt:     row.ActualAt.Time,
		})
	}

	return deals, nil
}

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

func (r *Repository) DeleteBestDeal(ctx context.Context, itemID int64) error {
	if err := r.q(ctx).DeleteBestDeal(ctx, itemID); err != nil {
		return fmt.Errorf("delete best deal: %w", err)
	}

	return nil
}
