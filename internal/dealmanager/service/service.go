package service

import (
	"context"

	"pricemon/internal/apperr"
	"pricemon/internal/dealmanager/model"
)

var ErrInvalidSettings = apperr.New(apperr.Invalid, "invalid_request", "invalid settings")

type dealmanagerRepository interface {
	GetSettings(ctx context.Context) (model.Settings, error)
	UpdateSettings(ctx context.Context, settings model.Settings) (model.Settings, error)
}

type Service struct {
	repo dealmanagerRepository
}

func New(repo dealmanagerRepository) *Service {
	return &Service{repo: repo}
}
