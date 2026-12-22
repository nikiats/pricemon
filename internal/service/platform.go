package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	apperr "pricemon/internal/domain"
	model "pricemon/internal/domain"
	repository "pricemon/internal/repository/postgres"
)

var (
	ErrPlatformNotFound = apperr.NewError(apperr.NotFound, "not_found", "platform not found")
	ErrNameTaken        = apperr.NewError(apperr.Conflict, "platform_name_taken", "platform name already taken")
)

// platformStore определяет методы хранения площадок и связанных с ними предметов.
type platformStore interface {
	WithTx(ctx context.Context, fn func(context.Context) error) error

	ListPlatforms(ctx context.Context) ([]model.Platform, error)
	GetPlatform(ctx context.Context, id uuid.UUID) (model.Platform, error)
	CreatePlatform(ctx context.Context, name model.Name) (model.Platform, error)
	DeletePlatform(ctx context.Context, id uuid.UUID) error
	ListItemsOfPlatform(ctx context.Context, platformID uuid.UUID) ([]int64, error)
}

// platformDealRefresher определяет пересчет сделки после удаления площадки.
type platformDealRefresher interface {
	Refresh(ctx context.Context, itemID int64) error
}

// PlatformService выполняет действия с площадками.
type PlatformService struct {
	repo  platformStore
	deals platformDealRefresher
}

// NewPlatform создает сервис работы с площадками.
func NewPlatform(repo platformStore, deals platformDealRefresher) *PlatformService {
	return &PlatformService{repo: repo, deals: deals}
}

// List возвращает список площадок.
func (s *PlatformService) List(ctx context.Context) ([]model.Platform, error) {
	platforms, err := s.repo.ListPlatforms(ctx)
	if err != nil {
		return nil, fmt.Errorf("list platforms: %w", err)
	}

	return platforms, nil
}

// Get возвращает площадку по ID.
func (s *PlatformService) Get(ctx context.Context, id uuid.UUID) (model.Platform, error) {
	platform, err := s.repo.GetPlatform(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return model.Platform{}, ErrPlatformNotFound
	}
	return platform, err
}

// Create создает площадку с указанным именем.
func (s *PlatformService) Create(ctx context.Context, name model.Name) (model.Platform, error) {
	platform, err := s.repo.CreatePlatform(ctx, name)
	switch {
	case errors.Is(err, repository.ErrDuplicate):
		return model.Platform{}, ErrNameTaken
	case err != nil:
		return model.Platform{}, fmt.Errorf("create platform: %w", err)
	}

	return platform, nil
}

// Delete удаляет площадку и пересчитывает сделки по затронутым предметам.
// Удаление и пересчет выполняются в одной транзакции.
func (s *PlatformService) Delete(ctx context.Context, id uuid.UUID) error {
	err := s.repo.WithTx(ctx, func(ctx context.Context) error {
		return s.deleteInTx(ctx, id)
	})
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return ErrPlatformNotFound
	case err != nil:
		return fmt.Errorf("delete platform: %w", err)
	}

	return nil
}

// deleteInTx удаляет площадку и пересчитывает сделки в транзакции.
func (s *PlatformService) deleteInTx(ctx context.Context, id uuid.UUID) error {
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
}
