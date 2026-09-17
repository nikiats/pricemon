package executor

import (
	"context"
	"net/http"
	"time"

	"pricemon/internal/dealmanager/model"
	"pricemon/internal/httpx"
)

const maxBodyBytes = 1 << 20

type Service interface {
	ListExecutors(ctx context.Context) ([]model.Executor, error)
	CreateExecutor(ctx context.Context, name model.Name) (model.ExecutorWithKey, error)
	DeleteExecutor(ctx context.Context, id string) error
	RotateExecutorAPIKey(ctx context.Context, id string) (string, error)
}

type Handler struct {
	service Service
}

func New(service Service) *Handler {
	return &Handler{service: service}
}

type executor struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
}

type executorWithKey struct {
	executor
	APIKey string `json:"apiKey"`
}

type apiKey struct {
	APIKey string `json:"apiKey"`
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	found, err := h.service.ListExecutors(r.Context())
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	executors := make([]executor, 0, len(found))
	for _, item := range found {
		executors = append(executors, toExecutor(item))
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{"executors": executors})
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

	created, err := h.service.CreateExecutor(r.Context(), name)
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	w.Header().Set("Location", "/v1/executors/"+created.ID)
	httpx.WriteJSON(w, http.StatusCreated, executorWithKey{
		executor: toExecutor(created.Executor),
		APIKey:   created.APIKey,
	})
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.service.DeleteExecutor(r.Context(), r.PathValue("executorId")); err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) RotateAPIKey(w http.ResponseWriter, r *http.Request) {
	key, err := h.service.RotateExecutorAPIKey(r.Context(), r.PathValue("executorId"))
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, apiKey{APIKey: key})
}

func toExecutor(source model.Executor) executor {
	return executor{
		ID:        source.ID,
		Name:      source.Name.String(),
		CreatedAt: source.CreatedAt,
	}
}
