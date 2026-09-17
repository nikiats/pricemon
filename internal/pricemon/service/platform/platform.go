package platform

import (
	"context"
	"errors"
	"fmt"

	"pricemon/internal/apperr"
	"pricemon/internal/pricemon/model"
	"pricemon/internal/pricemon/repository"
)

var (
	ErrNotFound  = apperr.New(apperr.NotFound, "not_found", "platform not found")
	ErrNameTaken = apperr.New(apperr.Conflict, "platform_name_taken", "platform name already taken")
)

type store interface {
	WithTx(ctx context.Context, fn func(context.Context) error) error

	ListPlatforms(ctx context.Context) ([]model.Platform, error)
	CreatePlatform(ctx context.Context, name model.Name) (model.Platform, error)
	DeletePlatform(ctx context.Context, id int64) error
	ListItemsOfPlatform(ctx context.Context, platformID int64) ([]int64, error)
}

type dealRefresher interface {
	Refresh(ctx context.Context, itemID int64) error
}

type Service struct {
	repo  store
	deals dealRefresher
}

func New(repo store, deals dealRefresher) *Service {
	return &Service{repo: repo, deals: deals}
}

func (s *Service) List(ctx context.Context) ([]model.Platform, error) {
	platforms, err := s.repo.ListPlatforms(ctx)
	if err != nil {
		return nil, fmt.Errorf("list platforms: %w", err)
	}

	return platforms, nil
}

func (s *Service) Create(ctx context.Context, name model.Name) (model.Platform, error) {
	platform, err := s.repo.CreatePlatform(ctx, name)
	switch {
	case errors.Is(err, repository.ErrDuplicate):
		return model.Platform{}, ErrNameTaken
	case err != nil:
		return model.Platform{}, fmt.Errorf("create platform: %w", err)
	}

	return platform, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	err := s.repo.WithTx(ctx, func(ctx context.Context) error {
		items, err := s.repo.ListItemsOfPlatform(ctx, id)
		if err != nil {
			return err
		}

		if err := s.repo.DeletePlatform(ctx, id); err != nil {
			return err
		}

		for _, itemID := range items {
			if err := s.deals.Refresh(ctx, itemID); err != nil {
				return err
			}
		}

		return nil
	})
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return ErrNotFound
	case err != nil:
		return fmt.Errorf("delete platform: %w", err)
	}

	return nil
}
