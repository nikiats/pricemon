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

type executorService interface {
	auth.Service
	executor.Service
}

type tradingService interface {
	lease.Service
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

func New(
	settingsService settings.Service,
	executors executorService,
	trading tradingService,
	tokens httpx.ServiceTokens,
) *Handler {
	return &Handler{
		auth:     auth.New(executors, tokens),
		settings: settings.New(settingsService),
		executor: executor.New(executors),
		task:     task.New(trading),
		lease:    lease.New(trading),
		trade:    trade.New(trading),
	}
}
