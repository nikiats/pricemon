package repository

import (
	"context"
	"fmt"

	"pricemon/internal/pricemon/model"
	"pricemon/internal/pricemon/repository/db"
)

func (r *Repository) UpsertItem(ctx context.Context, name string) (model.Item, error) {
	id, err := r.q(ctx).UpsertItem(ctx, name)
	if err != nil {
		return model.Item{}, fmt.Errorf("upsert item: %w", err)
	}

	return model.Item{ID: id, Name: name}, nil
}

func (r *Repository) LockItem(ctx context.Context, itemID int64) (model.Item, error) {
	name, err := r.q(ctx).LockItem(ctx, itemID)
	if err != nil {
		return model.Item{}, fmt.Errorf("lock item: %w", classify(err))
	}

	return model.Item{ID: itemID, Name: name}, nil
}

func (r *Repository) UpsertOffer(ctx context.Context, platformID, itemID int64, side model.Side, price int64) (bool, error) {
	created, err := r.q(ctx).UpsertOffer(ctx, db.UpsertOfferParams{
		PlatformID: platformID,
		ItemID:     itemID,
		Side:       db.OfferSide(side),
		Price:      price,
	})
	if err != nil {
		return false, fmt.Errorf("upsert offer: %w", classify(err))
	}

	return created, nil
}

func (r *Repository) DeleteOffer(ctx context.Context, platformID, itemID int64, side model.Side) (bool, error) {
	affected, err := r.q(ctx).DeleteOffer(ctx, db.DeleteOfferParams{
		PlatformID: platformID,
		ItemID:     itemID,
		Side:       db.OfferSide(side),
	})
	if err != nil {
		return false, fmt.Errorf("delete offer: %w", err)
	}

	return affected > 0, nil
}

func (r *Repository) ListOffersOfItem(ctx context.Context, itemID int64) ([]model.PlatformOffer, error) {
	rows, err := r.q(ctx).ListOffersOfItem(ctx, itemID)
	if err != nil {
		return nil, fmt.Errorf("list offers of item: %w", err)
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

	return offers, nil
}
