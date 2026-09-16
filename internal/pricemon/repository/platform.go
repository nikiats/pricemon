package repository

import (
	"context"
	"fmt"

	"pricemon/internal/pricemon/model"
	"pricemon/internal/pricemon/repository/db"
)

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

func (r *Repository) CreatePlatform(ctx context.Context, name model.Name) (model.Platform, error) {
	row, err := r.q(ctx).CreatePlatform(ctx, name.String())
	if err != nil {
		return model.Platform{}, fmt.Errorf("create platform: %w", classify(err))
	}

	return toPlatform(row)
}

func (r *Repository) DeletePlatform(ctx context.Context, id int64) error {
	affected, err := r.q(ctx).DeletePlatform(ctx, id)
	if err != nil {
		return fmt.Errorf("delete platform: %w", classify(err))
	}
	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *Repository) ListItemsOfPlatform(ctx context.Context, platformID int64) ([]int64, error) {
	items, err := r.q(ctx).ListItemsOfPlatform(ctx, platformID)
	if err != nil {
		return nil, fmt.Errorf("list items of platform: %w", err)
	}

	return items, nil
}

func toPlatform(row db.Platform) (model.Platform, error) {
	name, err := model.NewName(row.Name)
	if err != nil {
		return model.Platform{}, fmt.Errorf("stored platform %d has invalid name %q", row.ID, row.Name)
	}

	return model.Platform{ID: row.ID, Name: name}, nil
}
