package handler

import (
	"net/http"

	"pricemon/internal/httpx"
)

const apiPrefix = "/v1"

func (h *Handler) Register(mux *http.ServeMux) {
	api := http.NewServeMux()
	h.registerAPI(api)

	mux.Handle(apiPrefix+"/", http.StripPrefix(apiPrefix, api))
}

func (h *Handler) registerAPI(mux *http.ServeMux) {
	worker := httpx.Chain(h.auth.Executor)
	web := httpx.Chain(h.auth.Service)

	mux.HandleFunc("POST /task-leases", worker(h.lease.Create))
	mux.HandleFunc("PATCH /task-leases/{leaseToken}", worker(h.lease.Extend))
	mux.HandleFunc("PUT /task-leases/{leaseToken}/result", worker(h.lease.PutResult))

	mux.HandleFunc("GET /settings", web(h.settings.Get))
	mux.HandleFunc("PUT /settings", web(h.settings.Put))

	mux.HandleFunc("GET /executors", web(h.executor.List))
	mux.HandleFunc("POST /executors", web(h.executor.Create))
	mux.HandleFunc("DELETE /executors/{executorId}", web(h.executor.Delete))
	mux.HandleFunc("POST /executors/{executorId}/api-key", web(h.executor.RotateAPIKey))

	mux.HandleFunc("GET /tasks", web(h.task.List))
	mux.HandleFunc("GET /tasks/{taskId}", web(h.task.Get))

	mux.HandleFunc("GET /trades", web(h.trade.List))
	mux.HandleFunc("GET /trades/{tradeId}", web(h.trade.Get))
	mux.HandleFunc("DELETE /trades/active", web(h.trade.DeleteActive))
}
