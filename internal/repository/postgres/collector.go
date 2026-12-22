package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	model "pricemon/internal/domain"
	"pricemon/internal/repository/postgres/db"
)

// ListCollectors возвращает сборщиков всех площадок.
func (r *Repository) ListCollectors(ctx context.Context) ([]model.Collector, error) {
	rows, err := r.q(ctx).ListCollectors(ctx)
	if err != nil {
		return nil, fmt.Errorf("list collectors: %w", err)
	}

	return toCollectors(rows)
}

// GetCollector возвращает сборщик по ID.
func (r *Repository) GetCollector(ctx context.Context, id string) (model.Collector, error) {
	collectorID, err := uuid.Parse(id)
	if err != nil {
		return model.Collector{}, ErrNotFound
	}
	row, err := r.q(ctx).GetCollector(ctx, collectorID)
	if err != nil {
		return model.Collector{}, fmt.Errorf("get collector: %w", classify(err))
	}
	return toCollector(row)
}

// ListCollectorsByPlatform возвращает сборщиков указанной площадки.
func (r *Repository) ListCollectorsByPlatform(ctx context.Context, platformID uuid.UUID) ([]model.Collector, error) {
	rows, err := r.q(ctx).ListCollectorsByPlatform(ctx, platformID)
	if err != nil {
		return nil, fmt.Errorf("list collectors by platform: %w", err)
	}

	return toCollectors(rows)
}

// CreateCollector создает сборщик площадки и сохраняет хеш его ключа.
func (r *Repository) CreateCollector(ctx context.Context, platformID uuid.UUID, name model.Name, keyHash []byte) (model.Collector, error) {
	row, err := r.q(ctx).CreateCollector(ctx, db.CreateCollectorParams{
		PlatformID: platformID,
		Name:       name.String(),
		ApiKeyHash: keyHash,
	})
	if err != nil {
		return model.Collector{}, fmt.Errorf("create collector: %w", classify(err))
	}

	return toCollector(row)
}

// DeleteCollector удаляет сборщик с указанным ID.
func (r *Repository) DeleteCollector(ctx context.Context, id string) error {
	collectorID, err := uuid.Parse(id)
	if err != nil {
		return ErrNotFound
	}

	affected, err := r.q(ctx).DeleteCollector(ctx, collectorID)
	if err != nil {
		return fmt.Errorf("delete collector: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// SetCollectorAPIKey заменяет сохраненный хеш ключа сборщика.
func (r *Repository) SetCollectorAPIKey(ctx context.Context, id string, keyHash []byte) (model.Collector, error) {
	collectorID, err := uuid.Parse(id)
	if err != nil {
		return model.Collector{}, ErrNotFound
	}

	row, err := r.q(ctx).SetCollectorAPIKey(ctx, db.SetCollectorAPIKeyParams{
		ID:         collectorID,
		ApiKeyHash: keyHash,
	})
	if err != nil {
		return model.Collector{}, fmt.Errorf("set collector api key: %w", classify(err))
	}

	return toCollector(row)
}

// GetCollectorByAPIKeyHash возвращает сборщик по хешу его ключа доступа.
func (r *Repository) GetCollectorByAPIKeyHash(ctx context.Context, keyHash []byte) (model.Collector, error) {
	row, err := r.q(ctx).GetCollectorByAPIKeyHash(ctx, keyHash)
	if err != nil {
		return model.Collector{}, fmt.Errorf("get collector by api key hash: %w", classify(err))
	}

	return toCollector(row)
}

// toCollectors преобразует строки сборщиков в предметные модели.
func toCollectors(rows []db.Collector) ([]model.Collector, error) {
	collectors := make([]model.Collector, 0, len(rows))
	for _, row := range rows {
		collector, err := toCollector(row)
		if err != nil {
			return nil, err
		}
		collectors = append(collectors, collector)
	}

	return collectors, nil
}

// toCollector преобразует строку сборщика в предметную модель и проверяет его имя.
func toCollector(row db.Collector) (model.Collector, error) {
	name, err := model.NewName(row.Name)
	if err != nil {
		return model.Collector{}, fmt.Errorf("stored collector %s has invalid name %q", row.ID, row.Name)
	}

	return model.Collector{
		ID:         row.ID.String(),
		PlatformID: row.PlatformID,
		Name:       name,
		CreatedAt:  row.CreatedAt.Time,
	}, nil
}
