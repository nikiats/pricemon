package http

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	model "pricemon/internal/domain"
)

const platformMaxBodyBytes = 1 << 20

// platformService определяет действия с площадками, доступные через HTTP.
type platformService interface {
	List(ctx context.Context) ([]model.Platform, error)
	Get(ctx context.Context, id uuid.UUID) (model.Platform, error)
	Create(ctx context.Context, name model.Name) (model.Platform, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// platformHandler обрабатывает запросы управления площадками.
type platformHandler struct {
	service platformService
}

// newPlatformHandler создает обработчик запросов площадок.
func newPlatformHandler(service platformService) *platformHandler {
	return &platformHandler{service: service}
}

type platform struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// List возвращает список площадок.
func (h *platformHandler) List(w http.ResponseWriter, r *http.Request) {
	found, err := h.service.List(r.Context())
	if err != nil {
		WriteAppError(w, r, err)
		return
	}

	platforms := make([]platform, 0, len(found))
	for _, item := range found {
		platforms = append(platforms, platform{ID: item.ID, Name: item.Name.String()})
	}

	WriteJSON(w, http.StatusOK, map[string]any{"platforms": platforms})
}

// Get возвращает площадку по ID из адреса запроса.
func (h *platformHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("platformId"))
	if err != nil {
		WriteError(w, http.StatusNotFound, CodeNotFound)
		return
	}
	found, err := h.service.Get(r.Context(), id)
	if err != nil {
		WriteAppError(w, r, err)
		return
	}
	WriteJSON(w, http.StatusOK, platform{ID: found.ID, Name: found.Name.String()})
}

// Create создает площадку с именем из тела запроса.
func (h *platformHandler) Create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if !DecodeJSON(w, r, platformMaxBodyBytes, &body) {
		return
	}

	name, err := model.NewName(body.Name)
	if err != nil {
		WriteAppError(w, r, err)
		return
	}

	created, err := h.service.Create(r.Context(), name)
	if err != nil {
		WriteAppError(w, r, err)
		return
	}

	w.Header().Set("Location", "/v1/platforms/"+created.ID.String())
	WriteJSON(w, http.StatusCreated, platform{ID: created.ID, Name: created.Name.String()})
}

// Delete удаляет площадку по ID из адреса запроса.
func (h *platformHandler) Delete(w http.ResponseWriter, r *http.Request) {
	platformID, err := uuid.Parse(r.PathValue("platformId"))
	if err != nil {
		WriteError(w, http.StatusNotFound, CodeNotFound)
		return
	}

	if err := h.service.Delete(r.Context(), platformID); err != nil {
		WriteAppError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
