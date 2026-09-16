package service

import (
	"context"
	"errors"
	"fmt"

	"pricemon/internal/pricemon/model"
	"pricemon/internal/pricemon/repository"
)

func (s *Service) ApplyOfferChanges(ctx context.Context, platformID int64, changes model.OfferChanges) (model.OfferBatchResult, error) {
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

func (s *Service) applyItemChanges(ctx context.Context, platformID int64, itemName string, changes []model.OfferChange) (model.OfferBatchResult, error) {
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

		return s.refreshBestDeal(ctx, item.ID)
	})
	switch {
	case errors.Is(err, repository.ErrNoRelation):
		return model.OfferBatchResult{}, ErrUnknownPlatform
	case err != nil:
		return model.OfferBatchResult{}, fmt.Errorf("apply item changes: %w", err)
	}

	return result, nil
}

func groupByItem(changes model.OfferChanges) (map[string][]model.OfferChange, error) {
	items := make(map[string][]model.OfferChange)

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

func addChange(items map[string][]model.OfferChange, name string, change model.OfferChange) error {
	name, err := normalizeName(name)
	if err != nil || !change.Side.Valid() || change.Price < 0 {
		return ErrInvalidOffer
	}

	for _, existing := range items[name] {
		if existing.Side == change.Side {
			return ErrDuplicateOffer
		}
	}

	items[name] = append(items[name], change)
	return nil
}
