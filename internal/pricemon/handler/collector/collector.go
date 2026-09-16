package collector

import (
	"context"
	"net/http"
	"time"

	"pricemon/internal/httpx"
	"pricemon/internal/pricemon/model"
)

const maxBodyBytes = 1 << 20

type Service interface {
	ListCollectors(ctx context.Context, platformID int64) ([]model.Collector, error)
	CreateCollector(ctx context.Context, platformID int64, name model.Name) (model.CollectorWithKey, error)
	DeleteCollector(ctx context.Context, id string) error
	RotateCollectorAPIKey(ctx context.Context, id string) (string, error)
}

type Handler struct {
	service Service
}

func New(service Service) *Handler {
	return &Handler{service: service}
}

type collector struct {
	ID         string    `json:"id"`
	PlatformID int64     `json:"platformId"`
	Name       string    `json:"name"`
	CreatedAt  time.Time `json:"createdAt"`
}

type collectorWithKey struct {
	collector
	APIKey string `json:"apiKey"`
}

type apiKey struct {
	APIKey string `json:"apiKey"`
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	platformID, ok := httpx.OptionalQueryID(r, "platformId")
	if !ok {
		httpx.WriteError(w, http.StatusUnprocessableEntity, httpx.CodeInvalidRequest)
		return
	}

	found, err := h.service.ListCollectors(r.Context(), platformID)
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	collectors := make([]collector, 0, len(found))
	for _, item := range found {
		collectors = append(collectors, toCollector(item))
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{"collectors": collectors})
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PlatformID int64  `json:"platformId"`
		Name       string `json:"name"`
	}
	if !httpx.DecodeJSON(w, r, maxBodyBytes, &body) {
		return
	}

	name, err := model.NewName(body.Name)
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	created, err := h.service.CreateCollector(r.Context(), body.PlatformID, name)
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	w.Header().Set("Location", "/collectors/"+created.ID)
	httpx.WriteJSON(w, http.StatusCreated, collectorWithKey{
		collector: toCollector(created.Collector),
		APIKey:    created.APIKey,
	})
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.service.DeleteCollector(r.Context(), r.PathValue("collectorId")); err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) RotateAPIKey(w http.ResponseWriter, r *http.Request) {
	key, err := h.service.RotateCollectorAPIKey(r.Context(), r.PathValue("collectorId"))
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, apiKey{APIKey: key})
}

func toCollector(source model.Collector) collector {
	return collector{
		ID:         source.ID,
		PlatformID: source.PlatformID,
		Name:       source.Name.String(),
		CreatedAt:  source.CreatedAt,
	}
}
