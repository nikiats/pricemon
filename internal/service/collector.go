package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"

	"github.com/google/uuid"

	apperr "pricemon/internal/domain"
	model "pricemon/internal/domain"
	repository "pricemon/internal/repository/postgres"
)

var (
	ErrCollectorNotFound        = apperr.NewError(apperr.NotFound, "not_found", "collector not found")
	ErrCollectorUnknownPlatform = apperr.NewError(apperr.Invalid, "unknown_platform", "platform does not exist")
)

// collectorStore определяет методы хранения сборщиков и их ключей доступа.
type collectorStore interface {
	ListCollectors(ctx context.Context) ([]model.Collector, error)
	GetCollector(ctx context.Context, id string) (model.Collector, error)
	ListCollectorsByPlatform(ctx context.Context, platformID uuid.UUID) ([]model.Collector, error)
	CreateCollector(ctx context.Context, platformID uuid.UUID, name model.Name, keyHash []byte) (model.Collector, error)
	DeleteCollector(ctx context.Context, id string) error
	SetCollectorAPIKey(ctx context.Context, id string, keyHash []byte) (model.Collector, error)
	GetCollectorByAPIKeyHash(ctx context.Context, keyHash []byte) (model.Collector, error)
}

// CollectorService выполняет действия со сборщиками предложений.
type CollectorService struct {
	repo collectorStore
}

// NewCollector создает сервис работы со сборщиками.
func NewCollector(repo collectorStore) *CollectorService {
	return &CollectorService{repo: repo}
}

// List возвращает сборщиков площадки с platformID.
// Если platformID не указан, возвращает сборщиков всех площадок.
func (s *CollectorService) List(ctx context.Context, platformID uuid.UUID) ([]model.Collector, error) {
	if platformID == uuid.Nil {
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

// Get возвращает сборщик по ID.
func (s *CollectorService) Get(ctx context.Context, id string) (model.Collector, error) {
	collector, err := s.repo.GetCollector(ctx, id)
	if errors.Is(err, repository.ErrNotFound) {
		return model.Collector{}, ErrCollectorNotFound
	}
	return collector, err
}

// Create создает сборщик площадки и выдает ему новый ключ доступа.
// В хранилище сохраняется только хеш ключа.
func (s *CollectorService) Create(ctx context.Context, platformID uuid.UUID, name model.Name) (model.CollectorWithKey, error) {
	apiKey, err := generateAPIKey()
	if err != nil {
		return model.CollectorWithKey{}, err
	}

	collector, err := s.repo.CreateCollector(ctx, platformID, name, hashAPIKey(apiKey))
	switch {
	case errors.Is(err, repository.ErrNoRelation):
		return model.CollectorWithKey{}, ErrCollectorUnknownPlatform
	case err != nil:
		return model.CollectorWithKey{}, fmt.Errorf("create collector: %w", err)
	}

	return model.CollectorWithKey{Collector: collector, APIKey: apiKey}, nil
}

// Delete удаляет сборщик с указанным ID.
func (s *CollectorService) Delete(ctx context.Context, id string) error {
	err := s.repo.DeleteCollector(ctx, id)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return ErrCollectorNotFound
	case err != nil:
		return fmt.Errorf("delete collector: %w", err)
	}

	return nil
}

// RotateAPIKey заменяет ключ доступа сборщика и возвращает новый ключ.
func (s *CollectorService) RotateAPIKey(ctx context.Context, id string) (string, error) {
	apiKey, err := generateAPIKey()
	if err != nil {
		return "", err
	}

	_, err = s.repo.SetCollectorAPIKey(ctx, id, hashAPIKey(apiKey))
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return "", ErrCollectorNotFound
	case err != nil:
		return "", fmt.Errorf("rotate collector api key: %w", err)
	}

	return apiKey, nil
}

// Resolve находит сборщик по его ключу доступа.
func (s *CollectorService) Resolve(ctx context.Context, apiKey string) (model.Collector, error) {
	collector, err := s.repo.GetCollectorByAPIKeyHash(ctx, hashAPIKey(apiKey))
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return model.Collector{}, ErrCollectorNotFound
	case err != nil:
		return model.Collector{}, fmt.Errorf("resolve collector: %w", err)
	}

	return collector, nil
}

// generateAPIKey генерирует случайный ключ доступа сборщика.
func generateAPIKey() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate api key: %w", err)
	}

	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// hashAPIKey вычисляет хеш ключа сборщика для хранения и поиска.
func hashAPIKey(key string) []byte {
	sum := sha256.Sum256([]byte(key))
	return sum[:]
}
