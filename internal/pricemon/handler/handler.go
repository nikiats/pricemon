package handler

import (
	"pricemon/internal/pricemon/handler/auth"
	"pricemon/internal/pricemon/handler/collector"
	"pricemon/internal/pricemon/handler/deal"
	"pricemon/internal/pricemon/handler/offer"
	"pricemon/internal/pricemon/handler/platform"

	"pricemon/internal/httpx"
)

type pricemonService interface {
	auth.Service
	collector.Service
	offer.Service
	platform.Service
}

type Handler struct {
	auth      *auth.Middleware
	offer     *offer.Handler
	platform  *platform.Handler
	collector *collector.Handler
	deal      *deal.Handler
}

func New(service pricemonService, deals deal.Reader, tokens httpx.ServiceTokens) *Handler {
	return &Handler{
		auth:      auth.New(service, tokens),
		offer:     offer.New(service),
		platform:  platform.New(service),
		collector: collector.New(service),
		deal:      deal.New(deals),
	}
}
