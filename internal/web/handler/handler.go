package handler

import (
	"pricemon/internal/web/config"
	"pricemon/internal/web/handler/auth"
	"pricemon/internal/web/handler/proxy"
	"pricemon/internal/web/handler/session"
	"pricemon/internal/web/handler/user"
)

const apiPrefix = "/v1"

type webService interface {
	auth.Service
	session.Service
	user.Service
}

type Handler struct {
	auth        *auth.Middleware
	user        *user.Handler
	session     *session.Handler
	pricemon    *proxy.Upstream
	dealmanager *proxy.Upstream
}

func New(service webService, upstreams config.Upstreams) (*Handler, error) {
	pricemon, err := proxy.New(upstreams.Pricemon, upstreams.PricemonToken, apiPrefix)
	if err != nil {
		return nil, err
	}

	dealmanager, err := proxy.New(upstreams.Dealmanager, upstreams.DealmanagerToken, apiPrefix)
	if err != nil {
		return nil, err
	}

	return &Handler{
		auth:        auth.New(service),
		user:        user.New(service),
		session:     session.New(service),
		pricemon:    pricemon,
		dealmanager: dealmanager,
	}, nil
}
