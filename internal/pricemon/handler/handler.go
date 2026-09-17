package handler

import (
	"pricemon/internal/httpx"
	"pricemon/internal/pricemon/handler/auth"
	"pricemon/internal/pricemon/handler/collector"
	"pricemon/internal/pricemon/handler/deal"
	"pricemon/internal/pricemon/handler/offer"
	"pricemon/internal/pricemon/handler/platform"
)

type collectorService interface {
	auth.Service
	collector.Service
}

type Handler struct {
	auth      *auth.Middleware
	offer     *offer.Handler
	platform  *platform.Handler
	collector *collector.Handler
	deal      *deal.Handler
}

func New(
	platforms platform.Service,
	collectors collectorService,
	offers offer.Service,
	deals deal.Reader,
	tokens httpx.ServiceTokens,
) *Handler {
	return &Handler{
		auth:      auth.New(collectors, tokens),
		offer:     offer.New(offers),
		platform:  platform.New(platforms),
		collector: collector.New(collectors),
		deal:      deal.New(deals),
	}
}
