package service

import (
	"context"
	"crypto/subtle"

	"pricemon/internal/apperr"
	"pricemon/internal/dealmanager/model"
)

var ErrInvalidSettings = apperr.New(apperr.Invalid, "invalid_request", "invalid settings")

type dealmanagerRepository interface {
	GetSettings(ctx context.Context) (model.Settings, error)
	UpdateSettings(ctx context.Context, settings model.Settings) (model.Settings, error)
}

type Service struct {
	repo         dealmanagerRepository
	serviceToken []byte
}

func New(repo dealmanagerRepository, serviceToken []byte) *Service {
	return &Service{
		repo:         repo,
		serviceToken: serviceToken,
	}
}

func (s *Service) IsServiceToken(token string) bool {
	return subtle.ConstantTimeCompare([]byte(token), s.serviceToken) == 1
}
