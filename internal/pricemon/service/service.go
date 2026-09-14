package service

import (
	"context"
	"errors"

	"pricemon/internal/pricemon/model"
)

var (
	ErrPlatformNameTaken = errors.New("platform name already taken")
	ErrUnknownPlatform   = errors.New("platform does not exist")
	ErrNotFound          = errors.New("not found")
	ErrDuplicateOffer    = errors.New("offer listed more than once")
	ErrInvalidOffer      = errors.New("invalid offer")
	ErrInvalidName       = errors.New("invalid name")
)

type pricemonRepository interface {
	ListPlatforms(ctx context.Context) ([]model.Platform, error)
	CreatePlatform(ctx context.Context, name string) (model.Platform, error)
	DeletePlatform(ctx context.Context, id int64) ([]model.Deal, error)

	ListCollectors(ctx context.Context) ([]model.Collector, error)
	ListCollectorsByPlatform(ctx context.Context, platformID int64) ([]model.Collector, error)
	CreateCollector(ctx context.Context, platformID int64, name string, keyHash []byte) (model.Collector, error)
	DeleteCollector(ctx context.Context, id string) error
	SetCollectorAPIKey(ctx context.Context, id string, keyHash []byte) (model.Collector, error)
	GetCollectorByAPIKeyHash(ctx context.Context, keyHash []byte) (model.Collector, error)

	ApplyItemChanges(ctx context.Context, platformID int64, itemName string, changes []model.OfferChange) (model.OfferBatchResult, []model.Deal, error)
	ListDeals(ctx context.Context) ([]model.Deal, error)
}

type dealPublisher interface {
	PublishDeals(ctx context.Context, deals []model.Deal) error
}

type Service struct {
	repo         pricemonRepository
	publisher    dealPublisher
	serviceToken []byte
}

func New(repo pricemonRepository, publisher dealPublisher, serviceToken []byte) *Service {
	return &Service{
		repo:         repo,
		publisher:    publisher,
		serviceToken: serviceToken,
	}
}
