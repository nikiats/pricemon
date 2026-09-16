package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"pricemon/internal/dealmanager/service"
	"pricemon/internal/httpx"
)

func writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidSettings):
		httpx.WriteError(w, http.StatusUnprocessableEntity, httpx.CodeInvalidRequest)
	default:
		slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
		httpx.WriteError(w, http.StatusInternalServerError, httpx.CodeInternalError)
	}
}
