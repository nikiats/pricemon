package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"pricemon/internal/dealmanager/model"
	"pricemon/internal/dealmanager/repository/db"
)

func (r *Repository) ListExecutors(ctx context.Context) ([]model.Executor, error) {
	rows, err := r.q(ctx).ListExecutors(ctx)
	if err != nil {
		return nil, fmt.Errorf("list executors: %w", err)
	}

	executors := make([]model.Executor, 0, len(rows))
	for _, row := range rows {
		executor, err := toExecutor(row)
		if err != nil {
			return nil, err
		}
		executors = append(executors, executor)
	}

	return executors, nil
}

func (r *Repository) CreateExecutor(ctx context.Context, name model.Name, keyHash []byte) (model.Executor, error) {
	row, err := r.q(ctx).CreateExecutor(ctx, db.CreateExecutorParams{
		Name:       name.String(),
		ApiKeyHash: keyHash,
	})
	if err != nil {
		return model.Executor{}, fmt.Errorf("create executor: %w", classify(err))
	}

	return toExecutor(row)
}

func (r *Repository) DeleteExecutor(ctx context.Context, id string) error {
	executorID, err := uuid.Parse(id)
	if err != nil {
		return ErrNotFound
	}

	affected, err := r.q(ctx).DeleteExecutor(ctx, executorID)
	if err != nil {
		return fmt.Errorf("delete executor: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *Repository) SetExecutorAPIKey(ctx context.Context, id string, keyHash []byte) error {
	executorID, err := uuid.Parse(id)
	if err != nil {
		return ErrNotFound
	}

	_, err = r.q(ctx).SetExecutorAPIKey(ctx, db.SetExecutorAPIKeyParams{
		ID:         executorID,
		ApiKeyHash: keyHash,
	})
	if err != nil {
		return fmt.Errorf("set executor api key: %w", classify(err))
	}

	return nil
}

func (r *Repository) GetExecutorByAPIKeyHash(ctx context.Context, keyHash []byte) (model.Executor, error) {
	row, err := r.q(ctx).GetExecutorByAPIKeyHash(ctx, keyHash)
	if err != nil {
		return model.Executor{}, fmt.Errorf("get executor by api key hash: %w", classify(err))
	}

	return toExecutor(row)
}

func toExecutor(row db.Executor) (model.Executor, error) {
	name, err := model.NewName(row.Name)
	if err != nil {
		return model.Executor{}, fmt.Errorf("stored executor %s has invalid name %q", row.ID, row.Name)
	}

	return model.Executor{
		ID:        row.ID.String(),
		Name:      name,
		CreatedAt: row.CreatedAt.Time,
	}, nil
}
