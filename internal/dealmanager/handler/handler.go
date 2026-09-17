package handler

import (
	"pricemon/internal/dealmanager/handler/auth"
	"pricemon/internal/dealmanager/handler/executor"
	"pricemon/internal/dealmanager/handler/lease"
	"pricemon/internal/dealmanager/handler/settings"
	"pricemon/internal/dealmanager/handler/task"
	"pricemon/internal/dealmanager/handler/trade"
	"pricemon/internal/httpx"
)

type dealmanagerService interface {
	auth.Service
	executor.Service
	lease.Service
	settings.Service
	task.Service
	trade.Service
}

type Handler struct {
	auth     *auth.Middleware
	settings *settings.Handler
	executor *executor.Handler
	task     *task.Handler
	lease    *lease.Handler
	trade    *trade.Handler
}

func New(service dealmanagerService, tokens httpx.ServiceTokens) *Handler {
	return &Handler{
		auth:     auth.New(service, tokens),
		settings: settings.New(service),
		executor: executor.New(service),
		task:     task.New(service),
		lease:    lease.New(service),
		trade:    trade.New(service),
	}
}
