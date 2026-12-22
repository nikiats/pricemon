package http

import (
	"log/slog"
	"net/http"

	apperr "pricemon/internal/domain"
)

// WriteAppError записывает ошибку приложения с соответствующим HTTP-статусом.
// Неизвестные ошибки журналируются и возвращаются как внутренние ошибки сервера.
func WriteAppError(w http.ResponseWriter, r *http.Request, err error) {
	if appErr, ok := apperr.From(err); ok {
		WriteError(w, statusOf(appErr.Kind()), appErr.Code())
		return
	}

	slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	WriteError(w, http.StatusInternalServerError, CodeInternalError)
}

// statusOf определяет HTTP-статус по категории ошибки приложения.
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
