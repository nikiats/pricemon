package handler

import (
	"context"
	"encoding/json"
	"net/http"

	"pricemon/internal/dealmanager/model"
)

const maxBodyBytes = 1 << 20

type dealmanagerService interface {
	IsServiceToken(token string) bool

	GetSettings(ctx context.Context) (model.Settings, error)
	UpdateSettings(ctx context.Context, settings model.Settings) (model.Settings, error)
}

type Handler struct {
	service dealmanagerService
}

func New(service dealmanagerService) *Handler {
	return &Handler{service: service}
}

func decodeBody(w http.ResponseWriter, r *http.Request, body any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(body); err != nil {
		writeError(w, http.StatusUnprocessableEntity, codeInvalidJSON)
		return false
	}

	return true
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
