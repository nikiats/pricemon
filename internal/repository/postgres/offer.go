package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	model "pricemon/internal/domain"
	"pricemon/internal/repository/postgres/db"
)

// GetOffer возвращает предложение площадки по SKU предмета и стороне.
func (r *Repository) GetOffer(ctx context.Context, platformID uuid.UUID, key model.OfferKey) (model.Offer, error) {
	row, err := r.q(ctx).GetOffer(ctx, db.GetOfferParams{PlatformID: platformID, Sku: key.SKU, Side: db.OfferSide(key.Side)})
	if err != nil {
		return model.Offer{}, fmt.Errorf("get offer: %w", classify(err))
	}
	return model.Offer{OfferKey: key, Name: row.Name, Price: row.Price}, nil
}

// GetItemBySKU возвращает предмет по SKU.
func (r *Repository) GetItemBySKU(ctx context.Context, sku string) (model.Item, error) {
	row, err := r.q(ctx).GetItemBySKU(ctx, sku)
	if err != nil {
		return model.Item{}, fmt.Errorf("get item: %w", classify(err))
	}
	name, err := model.NewName(row.Name)
	if err != nil {
		return model.Item{}, fmt.Errorf("stored item %d has invalid name %q", row.ID, row.Name)
	}
	return model.Item{ID: row.ID, SKU: sku, Name: name}, nil
}

// UpsertItem создает предмет или возвращает существующий по SKU.
func (r *Repository) UpsertItem(ctx context.Context, sku string, name model.Name) (model.Item, error) {
	id, err := r.q(ctx).UpsertItem(ctx, db.UpsertItemParams{Sku: sku, Name: name.String()})
	if err != nil {
		return model.Item{}, fmt.Errorf("upsert item: %w", err)
	}

	return model.Item{ID: id, SKU: sku, Name: name}, nil
}

// LockItem блокирует строку предмета и возвращает его данные.
// Для удержания блокировки до завершения операции должен вызываться в транзакции.
func (r *Repository) LockItem(ctx context.Context, itemID int64) (model.Item, error) {
	raw, err := r.q(ctx).LockItem(ctx, itemID)
	if err != nil {
		return model.Item{}, fmt.Errorf("lock item: %w", classify(err))
	}

	name, err := model.NewName(raw)
	if err != nil {
		return model.Item{}, fmt.Errorf("stored item %d has invalid name %q", itemID, raw)
	}

	return model.Item{ID: itemID, Name: name}, nil
}

// UpsertOffer создает или обновляет предложение предмета на площадке.
// Возвращает true, если предложение было создано.
func (r *Repository) UpsertOffer(ctx context.Context, platformID uuid.UUID, itemID int64, side model.Side, price int64) (bool, error) {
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

// DeleteOffer удаляет предложение предмета на площадке.
// Возвращает true, если предложение существовало.
func (r *Repository) DeleteOffer(ctx context.Context, platformID uuid.UUID, itemID int64, side model.Side) (bool, error) {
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

// ListOffersOfItem возвращает предложения предмета со всех площадок.
func (r *Repository) ListOffersOfItem(ctx context.Context, itemID int64) ([]model.PlatformOffer, error) {
	rows, err := r.q(ctx).ListOffersOfItem(ctx, itemID)
	if err != nil {
		return nil, fmt.Errorf("list offers of item: %w", err)
	}

	offers := make([]model.PlatformOffer, 0, len(rows))
	for _, row := range rows {
		name, err := model.NewName(row.PlatformName)
		if err != nil {
			return nil, fmt.Errorf("stored platform %s has invalid name %q", row.PlatformID, row.PlatformName)
		}

		side, err := model.ParseSide(string(row.Side))
		if err != nil {
			return nil, fmt.Errorf("stored offer of item %d has invalid side %q", itemID, row.Side)
		}

		offers = append(offers, model.PlatformOffer{
			Platform:  model.Platform{ID: row.PlatformID, Name: name},
			Side:      side,
			Price:     row.Price,
			UpdatedAt: row.UpdatedAt.Time,
		})
	}

	return offers, nil
}
