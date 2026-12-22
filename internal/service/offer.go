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
	ErrOfferUnknownPlatform = apperr.NewError(apperr.Invalid, "unknown_platform", "platform does not exist")
	ErrDuplicate            = apperr.NewError(apperr.Invalid, "duplicate_offer", "offer listed more than once")
	ErrOfferNotFound        = apperr.NewError(apperr.NotFound, "not_found", "offer not found")
)

// offerStore определяет методы хранения предметов и предложений площадок.
type offerStore interface {
	WithTx(ctx context.Context, fn func(context.Context) error) error
	GetOffer(ctx context.Context, platformID uuid.UUID, key model.OfferKey) (int64, error)

	UpsertItem(ctx context.Context, name model.Name) (model.Item, error)
	UpsertOffer(ctx context.Context, platformID uuid.UUID, itemID int64, side model.Side, price int64) (bool, error)
	DeleteOffer(ctx context.Context, platformID uuid.UUID, itemID int64, side model.Side) (bool, error)
}

// offerDealRefresher определяет пересчет сделки после изменения предложений.
type offerDealRefresher interface {
	Refresh(ctx context.Context, itemID int64) error
}

// OfferService применяет изменения предложений и обновляет лучшие сделки.
type OfferService struct {
	repo  offerStore
	deals offerDealRefresher
}

// NewOffer создает сервис работы с предложениями.
func NewOffer(repo offerStore, deals offerDealRefresher) *OfferService {
	return &OfferService{repo: repo, deals: deals}
}

// Get возвращает предложение площадки по предмету и стороне.
func (s *OfferService) Get(ctx context.Context, platformID uuid.UUID, key model.OfferKey) (model.Offer, error) {
	price, err := s.repo.GetOffer(ctx, platformID, key)
	if errors.Is(err, repository.ErrNotFound) {
		return model.Offer{}, ErrOfferNotFound
	}
	if err != nil {
		return model.Offer{}, err
	}
	return model.Offer{OfferKey: key, Price: price}, nil
}

// Apply применяет изменения предложений площадки и возвращает количество изменений.
// Изменения каждого предмета и пересчет его сделки выполняются в одной транзакции.
// Один предмет и сторона не могут повторяться в наборе изменений.
func (s *OfferService) Apply(ctx context.Context, platformID uuid.UUID, changes model.OfferChanges) (model.OfferBatchResult, error) {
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

// applyItemChanges применяет изменения одного предмета и пересчитывает его сделку.
func (s *OfferService) applyItemChanges(ctx context.Context, platformID uuid.UUID, itemName model.Name, changes []model.OfferChange) (model.OfferBatchResult, error) {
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
		return model.OfferBatchResult{}, ErrOfferUnknownPlatform
	case err != nil:
		return model.OfferBatchResult{}, fmt.Errorf("apply item changes: %w", err)
	}

	return result, nil
}

// groupByItem группирует изменения по предметам и проверяет отсутствие повторов.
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

// addChange добавляет изменение предмета, если его сторона еще не встречалась.
func addChange(items map[model.Name][]model.OfferChange, name model.Name, change model.OfferChange) error {
	for _, existing := range items[name] {
		if existing.Side == change.Side {
			return ErrDuplicate
		}
	}

	items[name] = append(items[name], change)
	return nil
}
