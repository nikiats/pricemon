package lease

import (
	"context"
	"net/http"
	"time"

	"pricemon/internal/dealmanager/handler/auth"
	"pricemon/internal/dealmanager/handler/task"
	"pricemon/internal/dealmanager/model"
	"pricemon/internal/httpx"
)

const maxBodyBytes = 1 << 20

type Service interface {
	ClaimTask(ctx context.Context, executorID, platformName string) (model.Lease, bool, error)
	ExtendLease(ctx context.Context, token string) (model.Lease, error)
	ReportTaskResult(ctx context.Context, token string, result model.TaskResult) error
}

type Handler struct {
	service Service
}

func New(service Service) *Handler {
	return &Handler{service: service}
}

type lease struct {
	Token string    `json:"token"`
	Until time.Time `json:"until"`
	Task  task.DTO  `json:"task"`
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	executorID, ok := auth.ExecutorID(r.Context())
	if !ok {
		httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeUnauthorized)
		return
	}

	var body struct {
		Platform string `json:"platform"`
	}
	if r.ContentLength > 0 && !httpx.DecodeJSON(w, r, maxBodyBytes, &body) {
		return
	}

	claimed, claimedOK, err := h.service.ClaimTask(r.Context(), executorID, body.Platform)
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}
	if !claimedOK {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	w.Header().Set("Location", "/v1/task-leases/"+claimed.Token)
	httpx.WriteJSON(w, http.StatusCreated, toLease(claimed))
}

func (h *Handler) Extend(w http.ResponseWriter, r *http.Request) {
	extended, err := h.service.ExtendLease(r.Context(), r.PathValue("leaseToken"))
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, toLease(extended))
}

func (h *Handler) PutResult(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Status string `json:"status"`
		Error  string `json:"error"`
	}
	if !httpx.DecodeJSON(w, r, maxBodyBytes, &body) {
		return
	}

	result, err := model.NewTaskResult(body.Status, body.Error)
	if err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	if err := h.service.ReportTaskResult(r.Context(), r.PathValue("leaseToken"), result); err != nil {
		httpx.WriteAppError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func toLease(source model.Lease) lease {
	return lease{
		Token: source.Token,
		Until: source.Until,
		Task:  task.ToDTO(source.Task),
	}
}
