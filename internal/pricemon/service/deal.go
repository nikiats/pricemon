package service

import (
	"context"

	"pricemon/internal/pricemon/model"
	"pricemon/internal/pricemon/outbox"
)

func (s *Service) refreshBestDeal(ctx context.Context, itemID int64) error {
	item, err := s.repo.LockItem(ctx, itemID)
	if err != nil {
		return err
	}

	offers, err := s.repo.ListOffersOfItem(ctx, itemID)
	if err != nil {
		return err
	}

	deal, found := model.FindBestDeal(item, offers)
	if !found {
		return s.repo.DeleteBestDeal(ctx, itemID)
	}

	changed, err := s.repo.SaveBestDeal(ctx, deal)
	if err != nil {
		return err
	}
	if !changed {
		return nil
	}

	message, err := outbox.DealMessage(deal)
	if err != nil {
		return err
	}

	return s.repo.AddOutboxMessage(ctx, message)
}
