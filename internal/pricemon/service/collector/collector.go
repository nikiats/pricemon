package collector

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"

	"pricemon/internal/apperr"
	"pricemon/internal/pricemon/model"
	"pricemon/internal/pricemon/repository"
)

var (
	ErrNotFound        = apperr.New(apperr.NotFound, "not_found", "collector not found")
	ErrUnknownPlatform = apperr.New(apperr.Invalid, "unknown_platform", "platform does not exist")
)

type store interface {
	ListCollectors(ctx context.Context) ([]model.Collector, error)
	ListCollectorsByPlatform(ctx context.Context, platformID int64) ([]model.Collector, error)
	CreateCollector(ctx context.Context, platformID int64, name model.Name, keyHash []byte) (model.Collector, error)
	DeleteCollector(ctx context.Context, id string) error
	SetCollectorAPIKey(ctx context.Context, id string, keyHash []byte) (model.Collector, error)
	GetCollectorByAPIKeyHash(ctx context.Context, keyHash []byte) (model.Collector, error)
}

type Service struct {
	repo store
}

func New(repo store) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, platformID int64) ([]model.Collector, error) {
	if platformID == 0 {
		collectors, err := s.repo.ListCollectors(ctx)
		if err != nil {
			return nil, fmt.Errorf("list collectors: %w", err)
		}

		return collectors, nil
	}

	collectors, err := s.repo.ListCollectorsByPlatform(ctx, platformID)
	if err != nil {
		return nil, fmt.Errorf("list collectors by platform: %w", err)
	}

	return collectors, nil
}

func (s *Service) Create(ctx context.Context, platformID int64, name model.Name) (model.CollectorWithKey, error) {
	apiKey, err := generateAPIKey()
	if err != nil {
		return model.CollectorWithKey{}, err
	}

	collector, err := s.repo.CreateCollector(ctx, platformID, name, hashAPIKey(apiKey))
	switch {
	case errors.Is(err, repository.ErrNoRelation):
		return model.CollectorWithKey{}, ErrUnknownPlatform
	case err != nil:
		return model.CollectorWithKey{}, fmt.Errorf("create collector: %w", err)
	}

	return model.CollectorWithKey{Collector: collector, APIKey: apiKey}, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	err := s.repo.DeleteCollector(ctx, id)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return ErrNotFound
	case err != nil:
		return fmt.Errorf("delete collector: %w", err)
	}

	return nil
}

func (s *Service) RotateAPIKey(ctx context.Context, id string) (string, error) {
	apiKey, err := generateAPIKey()
	if err != nil {
		return "", err
	}

	_, err = s.repo.SetCollectorAPIKey(ctx, id, hashAPIKey(apiKey))
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return "", ErrNotFound
	case err != nil:
		return "", fmt.Errorf("rotate collector api key: %w", err)
	}

	return apiKey, nil
}

func (s *Service) Resolve(ctx context.Context, apiKey string) (model.Collector, error) {
	collector, err := s.repo.GetCollectorByAPIKeyHash(ctx, hashAPIKey(apiKey))
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return model.Collector{}, ErrNotFound
	case err != nil:
		return model.Collector{}, fmt.Errorf("resolve collector: %w", err)
	}

	return collector, nil
}

func generateAPIKey() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate api key: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func hashAPIKey(key string) []byte {
	sum := sha256.Sum256([]byte(key))
	return sum[:]
}
