package offer

import (
	"context"
	"errors"
	"fmt"

	"pricemon/internal/apperr"
	"pricemon/internal/pricemon/model"
	"pricemon/internal/pricemon/repository"
)

var (
	ErrUnknownPlatform = apperr.New(apperr.Invalid, "unknown_platform", "platform does not exist")
	ErrDuplicate       = apperr.New(apperr.Invalid, "duplicate_offer", "offer listed more than once")
)

type store interface {
	WithTx(ctx context.Context, fn func(context.Context) error) error

	UpsertItem(ctx context.Context, name model.Name) (model.Item, error)
	UpsertOffer(ctx context.Context, platformID, itemID int64, side model.Side, price int64) (bool, error)
	DeleteOffer(ctx context.Context, platformID, itemID int64, side model.Side) (bool, error)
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

func (s *Service) Apply(ctx context.Context, platformID int64, changes model.OfferChanges) (model.OfferBatchResult, error) {
	items, err := groupByItem(changes)
	if err != nil {
		return model.OfferBatchResult{}, err
	}

	var total model.OfferBatchResult
	for name, itemChanges := range items {
		result, err := s.applyItemChanges(ctx, platformID, name, itemChanges)
		if err != nil {
			return model.OfferBatchResult{}, err
		}

		total.Created += result.Created
		total.Replaced += result.Replaced
		total.Deleted += result.Deleted
	}

	return total, nil
}

func (s *Service) applyItemChanges(ctx context.Context, platformID int64, itemName model.Name, changes []model.OfferChange) (model.OfferBatchResult, error) {
	var result model.OfferBatchResult

	err := s.repo.WithTx(ctx, func(ctx context.Context) error {
		item, err := s.repo.UpsertItem(ctx, itemName)
		if err != nil {
			return err
		}

		for _, change := range changes {
			if change.Delete {
				deleted, err := s.repo.DeleteOffer(ctx, platformID, item.ID, change.Side)
				if err != nil {
					return err
				}
				if deleted {
					result.Deleted++
				}
				continue
			}

			created, err := s.repo.UpsertOffer(ctx, platformID, item.ID, change.Side, change.Price)
			if err != nil {
				return err
			}
			if created {
				result.Created++
			} else {
				result.Replaced++
			}
		}

		return s.deals.Refresh(ctx, item.ID)
	})
	switch {
	case errors.Is(err, repository.ErrNoRelation):
		return model.OfferBatchResult{}, ErrUnknownPlatform
	case err != nil:
		return model.OfferBatchResult{}, fmt.Errorf("apply item changes: %w", err)
	}

	return result, nil
}

func groupByItem(changes model.OfferChanges) (map[model.Name][]model.OfferChange, error) {
	items := make(map[model.Name][]model.OfferChange)

	for _, offer := range changes.Set {
		change := model.OfferChange{Side: offer.Side, Price: offer.Price}
		if err := addChange(items, offer.ItemName, change); err != nil {
			return nil, err
		}
	}
	for _, key := range changes.Delete {
		change := model.OfferChange{Side: key.Side, Delete: true}
		if err := addChange(items, key.ItemName, change); err != nil {
			return nil, err
		}
	}

	return items, nil
}

func addChange(items map[model.Name][]model.OfferChange, name model.Name, change model.OfferChange) error {
	for _, existing := range items[name] {
		if existing.Side == change.Side {
			return ErrDuplicate
		}
	}

	items[name] = append(items[name], change)
	return nil
}
