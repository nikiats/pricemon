package handler

import (
	"net/http"

	"pricemon/internal/httpx"
)

const apiPrefix = "/v1"

func (h *Handler) Register(mux *http.ServeMux) {
	h.registerPages(mux)

	api := http.NewServeMux()
	h.registerAPI(api)

	mux.Handle(apiPrefix+"/", http.StripPrefix(apiPrefix, api))
}

func (h *Handler) registerPages(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", pageHandler("pages/index.html"))
	mux.HandleFunc("GET /login", pageHandler("pages/login.html"))
	mux.HandleFunc("GET /register", pageHandler("pages/register.html"))
	mux.HandleFunc("GET /menu", pageHandler("pages/menu.html"))
	mux.HandleFunc("GET /summary", pageHandler("pages/summary.html"))

	mux.HandleFunc("GET /css/", assetHandler("/css/", "css"))
	mux.HandleFunc("GET /js/", assetHandler("/js/", "js"))
}

func (h *Handler) registerAPI(mux *http.ServeMux) {
	authorized := httpx.Chain(h.AuthMiddleware)
	adminOnly := httpx.Chain(authorized, h.RequireAdmin)

	mux.HandleFunc("POST /users", h.Signup)
	mux.HandleFunc("POST /sessions", h.Login)
	mux.HandleFunc("DELETE /sessions/current", authorized(h.Logout))

	mux.HandleFunc("GET /summary", authorized(proxyAs(h.pricemon, "/v1/deals")))

	mux.HandleFunc("GET /settings", adminOnly(proxyAs(h.dealmanager, "/v1/settings")))
	mux.HandleFunc("PUT /settings", adminOnly(proxyAs(h.dealmanager, "/v1/settings")))
}
