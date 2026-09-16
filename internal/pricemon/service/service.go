package service

import (
	"context"
	"errors"

	"pricemon/internal/pricemon/model"
	"pricemon/internal/pricemon/outbox"
)

var (
	ErrPlatformNameTaken = errors.New("platform name already taken")
	ErrUnknownPlatform   = errors.New("platform does not exist")
	ErrNotFound          = errors.New("not found")
	ErrDuplicateOffer    = errors.New("offer listed more than once")
	ErrInvalidOffer      = errors.New("invalid offer")
	ErrInvalidName       = errors.New("invalid name")
)

type transactor interface {
	WithTx(ctx context.Context, fn func(context.Context) error) error
}

type platformRepository interface {
	ListPlatforms(ctx context.Context) ([]model.Platform, error)
	CreatePlatform(ctx context.Context, name string) (model.Platform, error)
	DeletePlatform(ctx context.Context, id int64) error
	ListItemsOfPlatform(ctx context.Context, platformID int64) ([]int64, error)
}

type collectorRepository interface {
	ListCollectors(ctx context.Context) ([]model.Collector, error)
	ListCollectorsByPlatform(ctx context.Context, platformID int64) ([]model.Collector, error)
	CreateCollector(ctx context.Context, platformID int64, name string, keyHash []byte) (model.Collector, error)
	DeleteCollector(ctx context.Context, id string) error
	SetCollectorAPIKey(ctx context.Context, id string, keyHash []byte) (model.Collector, error)
	GetCollectorByAPIKeyHash(ctx context.Context, keyHash []byte) (model.Collector, error)
}

type offerRepository interface {
	UpsertItem(ctx context.Context, name string) (model.Item, error)
	LockItem(ctx context.Context, itemID int64) (model.Item, error)
	UpsertOffer(ctx context.Context, platformID, itemID int64, side model.Side, price int64) (bool, error)
	DeleteOffer(ctx context.Context, platformID, itemID int64, side model.Side) (bool, error)
	ListOffersOfItem(ctx context.Context, itemID int64) ([]model.PlatformOffer, error)
}

type dealRepository interface {
	ListDeals(ctx context.Context) ([]model.Deal, error)
	SaveBestDeal(ctx context.Context, deal model.Deal) (bool, error)
	DeleteBestDeal(ctx context.Context, itemID int64) error
	AddOutboxMessage(ctx context.Context, message outbox.Message) error
}

type pricemonRepository interface {
	transactor
	platformRepository
	collectorRepository
	offerRepository
	dealRepository
}

type Service struct {
	repo         pricemonRepository
	serviceToken []byte
}

func New(repo pricemonRepository, serviceToken []byte) *Service {
	return &Service{
		repo:         repo,
		serviceToken: serviceToken,
	}
}
