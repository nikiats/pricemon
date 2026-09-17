package repository

import (
	"context"
	"fmt"
	"time"

	"pricemon/internal/dealmanager/model"
	"pricemon/internal/dealmanager/repository/db"
)

func (r *Repository) GetSettings(ctx context.Context) (model.Settings, error) {
	row, err := r.q(ctx).GetSettings(ctx)
	if err != nil {
		return model.Settings{}, fmt.Errorf("get settings: %w", err)
	}

	return toSettings(row), nil
}

func (r *Repository) UpdateSettings(ctx context.Context, settings model.Settings) (model.Settings, error) {
	row, err := r.q(ctx).UpdateSettings(ctx, db.UpdateSettingsParams{
		MinimumProfit:           settings.MinimumProfit,
		MaximumBuyPrice:         settings.MaximumBuyPrice,
		MaximumDealAgeSecs:      seconds(settings.MaximumDealAge),
		MaximumConcurrentTrades: int32(settings.MaximumConcurrentTrades),
		TaskLeaseSecs:           seconds(settings.TaskLease),
	})
	if err != nil {
		return model.Settings{}, fmt.Errorf("update settings: %w", err)
	}

	return toSettings(row), nil
}

func toSettings(row db.Setting) model.Settings {
	return model.Settings{
		MinimumProfit:           row.MinimumProfit,
		MaximumBuyPrice:         row.MaximumBuyPrice,
		MaximumDealAge:          time.Duration(row.MaximumDealAgeSecs) * time.Second,
		MaximumConcurrentTrades: int(row.MaximumConcurrentTrades),
		TaskLease:               time.Duration(row.TaskLeaseSecs) * time.Second,
	}
}

func seconds(value time.Duration) int32 {
	return int32(value / time.Second)
}
