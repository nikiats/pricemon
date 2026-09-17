package settings

import (
	"context"
	"net/http"
	"time"

	"pricemon/internal/dealmanager/model"
	"pricemon/internal/httpx"
)

const maxBodyBytes = 1 << 20

type Service interface {
	GetSettings(ctx context.Context) (model.Settings, error)
	UpdateSettings(ctx context.Context, settings model.Settings) (model.Settings, error)
}

type Handler struct {
	service Service
}

func New(service Service) *Handler {
	return &Handler{service: service}
}

type settings struct {
	MinimumProfit           int64 `json:"minimumProfit"`
	MaximumBuyPrice         int64 `json:"maximumBuyPrice"`
	MaximumDealAgeSecs      int32 `json:"maximumDealAgeSecs"`
	MaximumConcurrentTrades int32 `json:"maximumConcurrentTrades"`
	TaskLeaseSecs           int32 `json:"taskLeaseSecs"`
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	found, err := h.service.GetSettings(r.Context())
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, toSettings(found))
}

func (h *Handler) Put(w http.ResponseWriter, r *http.Request) {
	var body settings
	if !httpx.DecodeJSON(w, r, maxBodyBytes, &body) {
		return
	}

	updated, err := h.service.UpdateSettings(r.Context(), model.Settings{
		MinimumProfit:           body.MinimumProfit,
		MaximumBuyPrice:         body.MaximumBuyPrice,
		MaximumDealAge:          time.Duration(body.MaximumDealAgeSecs) * time.Second,
		MaximumConcurrentTrades: int(body.MaximumConcurrentTrades),
		TaskLease:               time.Duration(body.TaskLeaseSecs) * time.Second,
	})
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, toSettings(updated))
}

func toSettings(source model.Settings) settings {
	return settings{
		MinimumProfit:           source.MinimumProfit,
		MaximumBuyPrice:         source.MaximumBuyPrice,
		MaximumDealAgeSecs:      int32(source.MaximumDealAge / time.Second),
		MaximumConcurrentTrades: int32(source.MaximumConcurrentTrades),
		TaskLeaseSecs:           int32(source.TaskLease / time.Second),
	}
}
