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
	collector := httpx.Chain(h.auth.Collector)
	web := httpx.Chain(h.auth.Service)

	mux.HandleFunc("PUT /items/{itemName}/offers/{side}", collector(h.offer.Put))
	mux.HandleFunc("DELETE /items/{itemName}/offers/{side}", collector(h.offer.Delete))
	mux.HandleFunc("POST /offers/batch", collector(h.offer.PostBatch))

	mux.HandleFunc("GET /deals", web(h.deal.List))

	mux.HandleFunc("GET /platforms", web(h.platform.List))
	mux.HandleFunc("POST /platforms", web(h.platform.Create))
	mux.HandleFunc("DELETE /platforms/{platformId}", web(h.platform.Delete))

	mux.HandleFunc("GET /collectors", web(h.collector.List))
	mux.HandleFunc("POST /collectors", web(h.collector.Create))
	mux.HandleFunc("DELETE /collectors/{collectorId}", web(h.collector.Delete))
	mux.HandleFunc("POST /collectors/{collectorId}/api-key", web(h.collector.RotateAPIKey))
}
