package platform

import (
	"context"
	"net/http"
	"strconv"

	"pricemon/internal/httpx"
	"pricemon/internal/pricemon/model"
)

const maxBodyBytes = 1 << 20

type Service interface {
	ListPlatforms(ctx context.Context) ([]model.Platform, error)
	CreatePlatform(ctx context.Context, name model.Name) (model.Platform, error)
	DeletePlatform(ctx context.Context, id int64) error
}

type Handler struct {
	service Service
}

func New(service Service) *Handler {
	return &Handler{service: service}
}

type platform struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	found, err := h.service.ListPlatforms(r.Context())
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	platforms := make([]platform, 0, len(found))
	for _, item := range found {
		platforms = append(platforms, platform{ID: item.ID, Name: item.Name.String()})
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{"platforms": platforms})
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if !httpx.DecodeJSON(w, r, maxBodyBytes, &body) {
		return
	}

	name, err := model.NewName(body.Name)
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	created, err := h.service.CreatePlatform(r.Context(), name)
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	w.Header().Set("Location", "/platforms/"+strconv.FormatInt(created.ID, 10))
	httpx.WriteJSON(w, http.StatusCreated, platform{ID: created.ID, Name: created.Name.String()})
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	platformID, ok := httpx.PathID(r, "platformId")
	if !ok {
		httpx.WriteError(w, http.StatusNotFound, httpx.CodeNotFound)
		return
	}

	if err := h.service.DeletePlatform(r.Context(), platformID); err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
