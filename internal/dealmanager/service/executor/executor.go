package executor

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"

	"pricemon/internal/apperr"
	"pricemon/internal/dealmanager/model"
	"pricemon/internal/dealmanager/repository"
)

var (
	ErrNotFound  = apperr.New(apperr.NotFound, "not_found", "executor not found")
	ErrNameTaken = apperr.New(apperr.Conflict, "name_taken", "name already taken")
)

type repo interface {
	ListExecutors(ctx context.Context) ([]model.Executor, error)
	CreateExecutor(ctx context.Context, name model.Name, keyHash []byte) (model.Executor, error)
	DeleteExecutor(ctx context.Context, id string) error
	SetExecutorAPIKey(ctx context.Context, id string, keyHash []byte) error
	GetExecutorByAPIKeyHash(ctx context.Context, keyHash []byte) (model.Executor, error)
}

type Service struct {
	executors repo
}

func New(executors repo) *Service {
	return &Service{executors: executors}
}

func (s *Service) List(ctx context.Context) ([]model.Executor, error) {
	executors, err := s.executors.ListExecutors(ctx)
	if err != nil {
		return nil, fmt.Errorf("list executors: %w", err)
	}

	return executors, nil
}

func (s *Service) Create(ctx context.Context, name model.Name) (model.ExecutorWithKey, error) {
	apiKey, err := generateAPIKey()
	if err != nil {
		return model.ExecutorWithKey{}, err
	}

	executor, err := s.executors.CreateExecutor(ctx, name, hashAPIKey(apiKey))
	switch {
	case errors.Is(err, repository.ErrDuplicate):
		return model.ExecutorWithKey{}, ErrNameTaken
	case err != nil:
		return model.ExecutorWithKey{}, fmt.Errorf("create executor: %w", err)
	}

	return model.ExecutorWithKey{Executor: executor, APIKey: apiKey}, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	err := s.executors.DeleteExecutor(ctx, id)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return ErrNotFound
	case err != nil:
		return fmt.Errorf("delete executor: %w", err)
	}

	return nil
}

func (s *Service) RotateAPIKey(ctx context.Context, id string) (string, error) {
	apiKey, err := generateAPIKey()
	if err != nil {
		return "", err
	}

	err = s.executors.SetExecutorAPIKey(ctx, id, hashAPIKey(apiKey))
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return "", ErrNotFound
	case err != nil:
		return "", fmt.Errorf("rotate executor api key: %w", err)
	}

	return apiKey, nil
}

func (s *Service) Resolve(ctx context.Context, apiKey string) (model.Executor, error) {
	executor, err := s.executors.GetExecutorByAPIKeyHash(ctx, hashAPIKey(apiKey))
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return model.Executor{}, ErrNotFound
	case err != nil:
		return model.Executor{}, fmt.Errorf("resolve executor: %w", err)
	}

	return executor, nil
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
