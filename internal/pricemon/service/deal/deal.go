package deal

import (
	"context"

	"pricemon/internal/pricemon/model"
	"pricemon/internal/pricemon/outbox"
)

type store interface {
	LockItem(ctx context.Context, itemID int64) (model.Item, error)
	ListOffersOfItem(ctx context.Context, itemID int64) ([]model.PlatformOffer, error)
	SaveBestDeal(ctx context.Context, deal model.Deal) (bool, error)
	DeleteBestDeal(ctx context.Context, itemID int64) error
	AddOutboxMessage(ctx context.Context, message outbox.Message) error
}

type Service struct {
	repo store
}

func New(repo store) *Service {
	return &Service{repo: repo}
}

func (s *Service) Refresh(ctx context.Context, itemID int64) error {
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

	changed, err := s.repo.SaveBestDeal(ctx, best)
	if err != nil {
		return err
	}
	if !changed {
		return nil
	}

	message, err := outbox.DealMessage(best)
	if err != nil {
		return err
	}

	return s.repo.AddOutboxMessage(ctx, message)
}
