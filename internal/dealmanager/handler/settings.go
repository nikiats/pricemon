package handler

import (
	"net/http"
	"time"

	"pricemon/internal/dealmanager/model"
)

type settings struct {
	MinimumProfit          int64 `json:"minimumProfit"`
	MaximumBuyPrice        int64 `json:"maximumBuyPrice"`
	MaximumDealAgeSecs     int32 `json:"maximumDealAgeSecs"`
	MaximumConcurrentDeals int32 `json:"maximumConcurrentDeals"`
}

func (h *Handler) GetSettings(w http.ResponseWriter, r *http.Request) {
	found, err := h.service.GetSettings(r.Context())
	if err != nil {
		writeServiceError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, toSettings(found))
}

func (h *Handler) PutSettings(w http.ResponseWriter, r *http.Request) {
	var body settings
	if !decodeBody(w, r, &body) {
		return
	}

	updated, err := h.service.UpdateSettings(r.Context(), model.Settings{
		MinimumProfit:          body.MinimumProfit,
		MaximumBuyPrice:        body.MaximumBuyPrice,
		MaximumDealAge:         time.Duration(body.MaximumDealAgeSecs) * time.Second,
		MaximumConcurrentDeals: int(body.MaximumConcurrentDeals),
	})
	if err != nil {
		writeServiceError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, toSettings(updated))
}

func toSettings(source model.Settings) settings {
	return settings{
		MinimumProfit:          source.MinimumProfit,
		MaximumBuyPrice:        source.MaximumBuyPrice,
		MaximumDealAgeSecs:     int32(source.MaximumDealAge / time.Second),
		MaximumConcurrentDeals: int32(source.MaximumConcurrentDeals),
	}
}
