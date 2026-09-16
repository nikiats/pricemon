package handler

import (
	"context"

	"pricemon/internal/dealmanager/model"
)

const maxBodyBytes = 1 << 20

type dealmanagerService interface {
	IsServiceToken(token string) bool

	GetSettings(ctx context.Context) (model.Settings, error)
	UpdateSettings(ctx context.Context, settings model.Settings) (model.Settings, error)
}

type Handler struct {
	service dealmanagerService
}

func New(service dealmanagerService) *Handler {
	return &Handler{service: service}
}
