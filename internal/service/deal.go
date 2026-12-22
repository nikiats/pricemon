package service

import (
	"context"

	model "pricemon/internal/domain"
)

// dealStore определяет методы хранения данных для пересчета сделки.
type dealStore interface {
	LockItem(ctx context.Context, itemID int64) (model.Item, error)
	ListOffersOfItem(ctx context.Context, itemID int64) ([]model.PlatformOffer, error)
	SaveBestDeal(ctx context.Context, deal model.Deal) (bool, error)
	DeleteBestDeal(ctx context.Context, itemID int64) error
}

// DealService выполняет пересчет лучшей сделки по предмету.
type DealService struct {
	repo dealStore
}

// NewDeal создает сервис пересчета сделок.
func NewDeal(repo dealStore) *DealService {
	return &DealService{repo: repo}
}

// Refresh блокирует предмет, находит лучшую сделку по его предложениям и сохраняет ее.
// Если подходящей сделки нет, удаляет ранее сохраненную.
func (s *DealService) Refresh(ctx context.Context, itemID int64) error {
	item, err := s.repo.LockItem(ctx, itemID)
	if err != nil {
		return err
	}

	offers, err := s.repo.ListOffersOfItem(ctx, itemID)
	if err != nil {
		return err
	}

	best, found := model.FindBestDeal(item, offers)
	if !found {
		return s.repo.DeleteBestDeal(ctx, itemID)
	}

	_, err = s.repo.SaveBestDeal(ctx, best)
	return err
}
