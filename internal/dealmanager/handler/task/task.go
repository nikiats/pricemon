package task

import (
	"context"
	"net/http"
	"time"

	"pricemon/internal/dealmanager/model"
	"pricemon/internal/httpx"
)

const (
	defaultLimit = 100
	maxLimit     = 500
)

type Service interface {
	ListTasks(ctx context.Context, limit, offset int32) ([]model.Task, error)
	GetTask(ctx context.Context, id int64) (model.Task, error)
}

type Handler struct {
	service Service
}

func New(service Service) *Handler {
	return &Handler{service: service}
}

type DTO struct {
	ID           int64      `json:"id"`
	TradeID      int64      `json:"tradeId"`
	Action       string     `json:"action"`
	ItemName     string     `json:"itemName"`
	PlatformName string     `json:"platformName"`
	Price        int64      `json:"price"`
	Status       string     `json:"status"`
	Error        string     `json:"error,omitempty"`
	ExecutorID   string     `json:"executorId,omitempty"`
	LeaseUntil   *time.Time `json:"leaseUntil,omitempty"`
	CreatedAt    time.Time  `json:"createdAt"`
	CompletedAt  *time.Time `json:"completedAt,omitempty"`
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	page, ok := httpx.RequestedPage(r, defaultLimit, maxLimit)
	if !ok {
		httpx.WriteError(w, http.StatusUnprocessableEntity, httpx.CodeInvalidRequest)
		return
	}

	found, err := h.service.ListTasks(r.Context(), page.Limit, page.Offset)
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{"tasks": Convert(found)})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathID(r, "taskId")
	if !ok {
		httpx.WriteError(w, http.StatusNotFound, httpx.CodeNotFound)
		return
	}

	found, err := h.service.GetTask(r.Context(), id)
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, ToDTO(found))
}

func Convert(source []model.Task) []DTO {
	tasks := make([]DTO, 0, len(source))
	for _, item := range source {
		tasks = append(tasks, ToDTO(item))
	}

	return tasks
}

func ToDTO(source model.Task) DTO {
	return DTO{
		ID:           source.ID,
		TradeID:      source.TradeID,
		Action:       string(source.Action),
		ItemName:     source.ItemName,
		PlatformName: source.PlatformName,
		Price:        source.Price,
		Status:       string(source.Status),
		Error:        source.Error,
		ExecutorID:   source.ExecutorID,
		LeaseUntil:   optionalTime(source.LeaseUntil),
		CreatedAt:    source.CreatedAt,
		CompletedAt:  optionalTime(source.CompletedAt),
	}
}

func optionalTime(value time.Time) *time.Time {
	if value.IsZero() {
		return nil
	}

	return &value
}
