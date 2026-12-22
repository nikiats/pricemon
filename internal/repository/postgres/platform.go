package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	model "pricemon/internal/domain"
	"pricemon/internal/repository/postgres/db"
)

// ListPlatforms возвращает список площадок.
func (r *Repository) ListPlatforms(ctx context.Context) ([]model.Platform, error) {
	rows, err := r.q(ctx).ListPlatforms(ctx)
	if err != nil {
		return nil, fmt.Errorf("list platforms: %w", err)
	}

	platforms := make([]model.Platform, 0, len(rows))
	for _, row := range rows {
		platform, err := toPlatform(row)
		if err != nil {
			return nil, err
		}
		platforms = append(platforms, platform)
	}

	return platforms, nil
}

// GetPlatform возвращает площадку по ID.
func (r *Repository) GetPlatform(ctx context.Context, id uuid.UUID) (model.Platform, error) {
	row, err := r.q(ctx).GetPlatform(ctx, id)
	if err != nil {
		return model.Platform{}, fmt.Errorf("get platform: %w", classify(err))
	}
	return toPlatform(row)
}

// CreatePlatform создает площадку с указанным именем.
func (r *Repository) CreatePlatform(ctx context.Context, name model.Name) (model.Platform, error) {
	row, err := r.q(ctx).CreatePlatform(ctx, name.String())
	if err != nil {
		return model.Platform{}, fmt.Errorf("create platform: %w", classify(err))
	}

	return toPlatform(row)
}

// DeletePlatform удаляет площадку с указанным ID.
func (r *Repository) DeletePlatform(ctx context.Context, id uuid.UUID) error {
	affected, err := r.q(ctx).DeletePlatform(ctx, id)
	if err != nil {
		return fmt.Errorf("delete platform: %w", classify(err))
	}
	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// ListItemsOfPlatform возвращает ID предметов с предложениями на площадке.
func (r *Repository) ListItemsOfPlatform(ctx context.Context, platformID uuid.UUID) ([]int64, error) {
	items, err := r.q(ctx).ListItemsOfPlatform(ctx, platformID)
	if err != nil {
		return nil, fmt.Errorf("list items of platform: %w", err)
	}

	return items, nil
}

// toPlatform преобразует строку площадки в предметную модель и проверяет ее имя.
func toPlatform(row db.Platform) (model.Platform, error) {
	name, err := model.NewName(row.Name)
	if err != nil {
		return model.Platform{}, fmt.Errorf("stored platform %s has invalid name %q", row.ID, row.Name)
	}

	return model.Platform{ID: row.ID, Name: name}, nil
}
