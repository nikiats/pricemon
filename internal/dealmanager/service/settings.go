package service

import (
	"context"
	"fmt"

	"pricemon/internal/dealmanager/model"
)

func (s *Service) GetSettings(ctx context.Context) (model.Settings, error) {
	settings, err := s.repo.GetSettings(ctx)
	if err != nil {
		return model.Settings{}, fmt.Errorf("get settings: %w", err)
	}

	return settings, nil
}

func (s *Service) UpdateSettings(ctx context.Context, settings model.Settings) (model.Settings, error) {
	if !settings.Valid() {
		return model.Settings{}, ErrInvalidSettings
	}

	updated, err := s.repo.UpdateSettings(ctx, settings)
	if err != nil {
		return model.Settings{}, fmt.Errorf("update settings: %w", err)
	}

	return updated, nil
}
