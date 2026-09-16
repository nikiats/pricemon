package handler

import (
	"context"

	"pricemon/internal/dealmanager/model"
	"pricemon/internal/httpx"
)

const maxBodyBytes = 1 << 20

type dealmanagerService interface {
	GetSettings(ctx context.Context) (model.Settings, error)
	UpdateSettings(ctx context.Context, settings model.Settings) (model.Settings, error)
}

type Handler struct {
	service dealmanagerService
	tokens  httpx.ServiceTokens
}

func New(service dealmanagerService, tokens httpx.ServiceTokens) *Handler {
	return &Handler{service: service, tokens: tokens}
}
