package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"pricemon/internal/httpx"
	"pricemon/internal/pricemon/model"
	"pricemon/internal/pricemon/service"
)

const (
	codePlatformNameTaken = "platform_name_taken"
	codeUnknownPlatform   = "unknown_platform"
	codeDuplicateOffer    = "duplicate_offer"
)

func writeServiceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, httpx.CodeNotFound)
	case errors.Is(err, service.ErrPlatformNameTaken):
		httpx.WriteError(w, http.StatusConflict, codePlatformNameTaken)
	case errors.Is(err, service.ErrUnknownPlatform):
		httpx.WriteError(w, http.StatusUnprocessableEntity, codeUnknownPlatform)
	case errors.Is(err, service.ErrDuplicateOffer):
		httpx.WriteError(w, http.StatusUnprocessableEntity, codeDuplicateOffer)
	case errors.Is(err, model.ErrInvalidName),
		errors.Is(err, model.ErrInvalidSide),
		errors.Is(err, model.ErrInvalidPrice):
		httpx.WriteError(w, http.StatusUnprocessableEntity, httpx.CodeInvalidRequest)
	default:
		slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
		httpx.WriteError(w, http.StatusInternalServerError, httpx.CodeInternalError)
	}
}
