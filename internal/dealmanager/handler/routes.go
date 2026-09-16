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
	web := httpx.Chain(h.ServiceAuth)

	mux.HandleFunc("GET /settings", web(h.GetSettings))
	mux.HandleFunc("PUT /settings", web(h.PutSettings))
}
