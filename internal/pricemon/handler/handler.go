package handler

import (
	"pricemon/internal/pricemon/handler/auth"
	"pricemon/internal/pricemon/handler/collector"
	"pricemon/internal/pricemon/handler/deal"
	"pricemon/internal/pricemon/handler/offer"
	"pricemon/internal/pricemon/handler/platform"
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

func New(service pricemonService, deals deal.Reader) *Handler {
	return &Handler{
		auth:      auth.New(service),
		offer:     offer.New(service),
		platform:  platform.New(service),
		collector: collector.New(service),
		deal:      deal.New(deals),
	}
}
