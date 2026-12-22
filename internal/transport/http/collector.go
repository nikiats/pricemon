package http

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"

	model "pricemon/internal/domain"
)

const collectorMaxBodyBytes = 1 << 20

// collectorService определяет действия со сборщиками, доступные через HTTP.
type collectorService interface {
	List(ctx context.Context, platformID uuid.UUID) ([]model.Collector, error)
	Get(ctx context.Context, id string) (model.Collector, error)
	Create(ctx context.Context, platformID uuid.UUID, name model.Name) (model.CollectorWithKey, error)
	Delete(ctx context.Context, id string) error
	RotateAPIKey(ctx context.Context, id string) (string, error)
}

// collectorHandler обрабатывает запросы управления сборщиками.
type collectorHandler struct {
	service collectorService
}

// newCollectorHandler создает обработчик запросов сборщиков.
func newCollectorHandler(service collectorService) *collectorHandler {
	return &collectorHandler{service: service}
}

type collector struct {
	ID         string    `json:"id"`
	PlatformID uuid.UUID `json:"platformId"`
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

// List возвращает список сборщиков с необязательным фильтром по площадке.
func (h *collectorHandler) List(w http.ResponseWriter, r *http.Request) {
	var platformID uuid.UUID
	if raw := r.URL.Query().Get("platformId"); raw != "" {
		var err error
		platformID, err = uuid.Parse(raw)
		if err != nil || platformID == uuid.Nil {
			WriteError(w, http.StatusUnprocessableEntity, CodeInvalidRequest)
			return
		}
	}

	found, err := h.service.List(r.Context(), platformID)
	if err != nil {
		WriteAppError(w, r, err)
		return
	}

	collectors := make([]collector, 0, len(found))
	for _, item := range found {
		collectors = append(collectors, toCollector(item))
	}

	WriteJSON(w, http.StatusOK, map[string]any{"collectors": collectors})
}

// Get возвращает сборщик по ID из адреса запроса без его ключа.
func (h *collectorHandler) Get(w http.ResponseWriter, r *http.Request) {
	found, err := h.service.Get(r.Context(), r.PathValue("collectorId"))
	if err != nil {
		WriteAppError(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, toCollector(found))
}

// Create создает сборщик и возвращает его вместе с ключом доступа.
func (h *collectorHandler) Create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PlatformID uuid.UUID `json:"platformId"`
		Name       string    `json:"name"`
	}
	if !DecodeJSON(w, r, collectorMaxBodyBytes, &body) {
		return
	}

	name, err := model.NewName(body.Name)
	if err != nil {
		WriteAppError(w, r, err)
		return
	}

	created, err := h.service.Create(r.Context(), body.PlatformID, name)
	if err != nil {
		WriteAppError(w, r, err)
		return
	}

	w.Header().Set("Location", "/v1/collectors/"+created.ID)
	w.Header().Set("Cache-Control", "no-store")
	WriteJSON(w, http.StatusCreated, collectorWithKey{
		collector: toCollector(created.Collector),
		APIKey:    created.APIKey,
	})
}

// Delete удаляет сборщик по ID из адреса запроса.
func (h *collectorHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Delete(r.Context(), r.PathValue("collectorId")); err != nil {
		WriteAppError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// RotateAPIKey заменяет ключ доступа сборщика и возвращает новый ключ.
func (h *collectorHandler) RotateAPIKey(w http.ResponseWriter, r *http.Request) {
	key, err := h.service.RotateAPIKey(r.Context(), r.PathValue("collectorId"))
	if err != nil {
		WriteAppError(w, r, err)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	WriteJSON(w, http.StatusOK, apiKey{APIKey: key})
}

// toCollector преобразует модель сборщика в данные HTTP-ответа.
func toCollector(source model.Collector) collector {
	return collector{
		ID:         source.ID,
		PlatformID: source.PlatformID,
		Name:       source.Name.String(),
		CreatedAt:  source.CreatedAt,
	}
}
