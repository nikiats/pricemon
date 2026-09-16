package httpx

import (
	"log/slog"
	"net/http"

	"pricemon/internal/apperr"
)

func WriteAppError(w http.ResponseWriter, r *http.Request, err error) {
	if appErr, ok := apperr.From(err); ok {
		WriteError(w, statusOf(appErr.Kind()), appErr.Code())
		return
	}

	slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	WriteError(w, http.StatusInternalServerError, CodeInternalError)
}

func statusOf(kind apperr.Kind) int {
	switch kind {
	case apperr.Invalid:
		return http.StatusUnprocessableEntity
	case apperr.Unauthorized:
		return http.StatusUnauthorized
	case apperr.Forbidden:
		return http.StatusForbidden
	case apperr.NotFound:
		return http.StatusNotFound
	case apperr.Conflict:
		return http.StatusConflict
	case apperr.Internal:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}
