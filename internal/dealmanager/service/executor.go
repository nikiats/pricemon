package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"

	"pricemon/internal/dealmanager/model"
	"pricemon/internal/dealmanager/repository"
)

func (s *Service) ListExecutors(ctx context.Context) ([]model.Executor, error) {
	executors, err := s.repo.ListExecutors(ctx)
	if err != nil {
		return nil, fmt.Errorf("list executors: %w", err)
	}

	return executors, nil
}

func (s *Service) CreateExecutor(ctx context.Context, name model.Name) (model.ExecutorWithKey, error) {
	apiKey, err := generateAPIKey()
	if err != nil {
		return model.ExecutorWithKey{}, err
	}

	executor, err := s.repo.CreateExecutor(ctx, name, hashAPIKey(apiKey))
	switch {
	case errors.Is(err, repository.ErrDuplicate):
		return model.ExecutorWithKey{}, ErrNameTaken
	case err != nil:
		return model.ExecutorWithKey{}, fmt.Errorf("create executor: %w", err)
	}

	return model.ExecutorWithKey{Executor: executor, APIKey: apiKey}, nil
}

func (s *Service) DeleteExecutor(ctx context.Context, id string) error {
	err := s.repo.DeleteExecutor(ctx, id)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return ErrNotFound
	case err != nil:
		return fmt.Errorf("delete executor: %w", err)
	}

	return nil
}

func (s *Service) RotateExecutorAPIKey(ctx context.Context, id string) (string, error) {
	apiKey, err := generateAPIKey()
	if err != nil {
		return "", err
	}

	err = s.repo.SetExecutorAPIKey(ctx, id, hashAPIKey(apiKey))
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return "", ErrNotFound
	case err != nil:
		return "", fmt.Errorf("rotate executor api key: %w", err)
	}

	return apiKey, nil
}

func (s *Service) ResolveExecutor(ctx context.Context, apiKey string) (model.Executor, error) {
	executor, err := s.repo.GetExecutorByAPIKeyHash(ctx, hashAPIKey(apiKey))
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
