package settings

import (
	"context"
	"fmt"

	"pricemon/internal/apperr"
	"pricemon/internal/dealmanager/model"
)

var ErrInvalid = apperr.New(apperr.Invalid, "invalid_request", "invalid settings")

type repository interface {
	GetSettings(ctx context.Context) (model.Settings, error)
	UpdateSettings(ctx context.Context, settings model.Settings) (model.Settings, error)
}

type Service struct {
	repo repository
}

func New(repo repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Get(ctx context.Context) (model.Settings, error) {
	settings, err := s.repo.GetSettings(ctx)
	if err != nil {
		return model.Settings{}, fmt.Errorf("get settings: %w", err)
	}

	return settings, nil
}

func (s *Service) Update(ctx context.Context, settings model.Settings) (model.Settings, error) {
	if !settings.Valid() {
		return model.Settings{}, ErrInvalid
	}

	updated, err := s.repo.UpdateSettings(ctx, settings)
	if err != nil {
		return model.Settings{}, fmt.Errorf("update settings: %w", err)
	}

	return updated, nil
}
