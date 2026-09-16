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
	collector := httpx.Chain(h.CollectorAuth)
	web := httpx.Chain(h.ServiceAuth)

	mux.HandleFunc("PUT /items/{itemName}/offers/{side}", collector(h.PutOffer))
	mux.HandleFunc("DELETE /items/{itemName}/offers/{side}", collector(h.DeleteOffer))
	mux.HandleFunc("POST /offers/batch", collector(h.PostOffersBatch))

	mux.HandleFunc("GET /deals", web(h.ListDeals))

	mux.HandleFunc("GET /platforms", web(h.ListPlatforms))
	mux.HandleFunc("POST /platforms", web(h.CreatePlatform))
	mux.HandleFunc("DELETE /platforms/{platformId}", web(h.DeletePlatform))

	mux.HandleFunc("GET /collectors", web(h.ListCollectors))
	mux.HandleFunc("POST /collectors", web(h.CreateCollector))
	mux.HandleFunc("DELETE /collectors/{collectorId}", web(h.DeleteCollector))
	mux.HandleFunc("POST /collectors/{collectorId}/api-key", web(h.RotateCollectorAPIKey))
}
