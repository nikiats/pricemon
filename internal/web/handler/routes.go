package handler

import (
	"net/http"

	"pricemon/internal/httpx"
	"pricemon/internal/web/ui"
)

func (h *Handler) Register(mux *http.ServeMux) {
	h.registerPages(mux)

	api := http.NewServeMux()
	h.registerAPI(api)

	mux.Handle(apiPrefix+"/", http.StripPrefix(apiPrefix, api))
}

func (h *Handler) registerPages(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", ui.Page("index.html"))
	mux.HandleFunc("GET /login", ui.Page("login.html"))
	mux.HandleFunc("GET /register", ui.Page("register.html"))
	mux.HandleFunc("GET /menu", ui.Page("menu.html"))
	mux.HandleFunc("GET /summary", ui.Page("summary.html"))

	mux.HandleFunc("GET /admin", ui.Page("admin.html"))
	mux.HandleFunc("GET /admin/platforms", ui.Page("platforms.html"))
	mux.HandleFunc("GET /admin/collectors", ui.Page("collectors.html"))
	mux.HandleFunc("GET /admin/executors", ui.Page("executors.html"))
	mux.HandleFunc("GET /admin/tasks", ui.Page("tasks.html"))
	mux.HandleFunc("GET /admin/trades", ui.Page("trades.html"))
	mux.HandleFunc("GET /admin/settings", ui.Page("settings.html"))

	mux.HandleFunc("GET /css/", ui.Assets("/css/", "css"))
	mux.HandleFunc("GET /js/", ui.Assets("/js/", "js"))
}

func (h *Handler) registerAPI(mux *http.ServeMux) {
	authorized := httpx.Chain(h.auth.Authorized)
	admin := httpx.Chain(authorized, h.auth.Admin)

	mux.HandleFunc("POST /users", h.user.Create)
	mux.HandleFunc("GET /users/me", authorized(h.user.Me))

	mux.HandleFunc("POST /sessions", h.session.Create)
	mux.HandleFunc("DELETE /sessions/current", authorized(h.session.DeleteCurrent))

	mux.HandleFunc("GET /deals", authorized(h.pricemon.Forward))

	mux.HandleFunc("GET /platforms", admin(h.pricemon.Forward))
	mux.HandleFunc("POST /platforms", admin(h.pricemon.Forward))
	mux.HandleFunc("DELETE /platforms/{platformId}", admin(h.pricemon.Forward))

	mux.HandleFunc("GET /collectors", admin(h.pricemon.Forward))
	mux.HandleFunc("POST /collectors", admin(h.pricemon.Forward))
	mux.HandleFunc("DELETE /collectors/{collectorId}", admin(h.pricemon.Forward))
	mux.HandleFunc("POST /collectors/{collectorId}/api-key", admin(h.pricemon.Forward))

	mux.HandleFunc("GET /settings", admin(h.dealmanager.Forward))
	mux.HandleFunc("PUT /settings", admin(h.dealmanager.Forward))

	mux.HandleFunc("GET /executors", admin(h.dealmanager.Forward))
	mux.HandleFunc("POST /executors", admin(h.dealmanager.Forward))
	mux.HandleFunc("DELETE /executors/{executorId}", admin(h.dealmanager.Forward))
	mux.HandleFunc("POST /executors/{executorId}/api-key", admin(h.dealmanager.Forward))

	mux.HandleFunc("GET /tasks", admin(h.dealmanager.Forward))
	mux.HandleFunc("GET /tasks/{taskId}", admin(h.dealmanager.Forward))

	mux.HandleFunc("GET /trades", admin(h.dealmanager.Forward))
	mux.HandleFunc("GET /trades/{tradeId}", admin(h.dealmanager.Forward))
	mux.HandleFunc("DELETE /trades/active", admin(h.dealmanager.Forward))
}
