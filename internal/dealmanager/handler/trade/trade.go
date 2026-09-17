package trade

import (
	"context"
	"net/http"
	"time"

	"pricemon/internal/dealmanager/handler/task"
	"pricemon/internal/dealmanager/model"
	"pricemon/internal/httpx"
)

const (
	defaultLimit = 100
	maxLimit     = 500
)

type Service interface {
	ListTrades(ctx context.Context, limit, offset int32) ([]model.Trade, error)
	GetTrade(ctx context.Context, id int64) (model.Trade, []model.Task, error)
	ResetActiveTrades(ctx context.Context) error
}

type Handler struct {
	service Service
}

func New(service Service) *Handler {
	return &Handler{service: service}
}

type trade struct {
	ID           int64      `json:"id"`
	ItemName     string     `json:"itemName"`
	BuyPlatform  string     `json:"buyPlatform"`
	SellPlatform string     `json:"sellPlatform"`
	BuyPrice     int64      `json:"buyPrice"`
	SellPrice    int64      `json:"sellPrice"`
	Profit       int64      `json:"profit"`
	Status       string     `json:"status"`
	Error        string     `json:"error,omitempty"`
	ActualAt     time.Time  `json:"actualAt"`
	CreatedAt    time.Time  `json:"createdAt"`
	FinishedAt   *time.Time `json:"finishedAt,omitempty"`
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	page, ok := httpx.RequestedPage(r, defaultLimit, maxLimit)
	if !ok {
		httpx.WriteError(w, http.StatusUnprocessableEntity, httpx.CodeInvalidRequest)
		return
	}

	found, err := h.service.ListTrades(r.Context(), page.Limit, page.Offset)
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	trades := make([]trade, 0, len(found))
	for _, item := range found {
		trades = append(trades, toTrade(item))
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{"trades": trades})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(r, "tradeId")
	if !ok {
		httpx.WriteError(w, http.StatusNotFound, httpx.CodeNotFound)
		return
	}

	found, tasks, err := h.service.GetTrade(r.Context(), id)
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"trade": toTrade(found),
		"tasks": task.Convert(tasks),
	})
}

func (h *Handler) DeleteActive(w http.ResponseWriter, r *http.Request) {
	if err := h.service.ResetActiveTrades(r.Context()); err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func toTrade(source model.Trade) trade {
	converted := trade{
		ID:           source.ID,
		ItemName:     source.ItemName,
		BuyPlatform:  source.BuyPlatform,
		SellPlatform: source.SellPlatform,
		BuyPrice:     source.BuyPrice,
		SellPrice:    source.SellPrice,
		Profit:       source.Profit(),
		Status:       string(source.Status),
		Error:        source.Error,
		ActualAt:     source.ActualAt,
		CreatedAt:    source.CreatedAt,
	}
	if !source.FinishedAt.IsZero() {
		finishedAt := source.FinishedAt
		converted.FinishedAt = &finishedAt
	}

	return converted
}
