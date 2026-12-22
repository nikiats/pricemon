package http

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"pricemon/internal/domain"
	"pricemon/internal/service"
)

type platformIDKey struct{}

// PlatformID возвращает ID площадки сборщика из контекста запроса.
func PlatformID(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(platformIDKey{}).(uuid.UUID)
	return id, ok
}

// collectorsAPI определяет действия со сборщиками и поиск сборщика по ключу.
type collectorsAPI interface {
	collectorService
	Resolve(context.Context, string) (domain.Collector, error)
}

// authentication создает обработчики проверки сессий и ключей сборщиков.
type authentication struct {
	sessions   *service.Sessions
	collectors collectorsAPI
}

// session добавляет проверку сессии администратора.
func (a authentication) session(next http.HandlerFunc) http.HandlerFunc {
	handler := sessionAuthentication{sessions: a.sessions, next: next}
	return handler.ServeHTTP
}

// collector добавляет проверку ключа сборщика.
func (a authentication) collector(next http.HandlerFunc) http.HandlerFunc {
	handler := collectorAuthentication{collectors: a.collectors, next: next}
	return handler.ServeHTTP
}

// sessionAuthentication проверяет токен сессии перед вызовом обработчика.
type sessionAuthentication struct {
	sessions *service.Sessions
	next     http.HandlerFunc
}

// ServeHTTP проверяет сессию и передает запрос обработчику.
func (h sessionAuthentication) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	token, ok := BearerToken(r)
	if !ok {
		WriteError(w, http.StatusUnauthorized, CodeUnauthorized)
		return
	}

	_, err := h.sessions.Authorize(r.Context(), token)
	if err != nil {
		if errors.Is(err, service.ErrInvalidSession) {
			WriteError(w, http.StatusUnauthorized, CodeUnauthorized)
		} else {
			WriteAppError(w, r, err)
		}
		return
	}
	h.next(w, r)
}

// collectorAuthentication проверяет ключ сборщика перед вызовом обработчика.
type collectorAuthentication struct {
	collectors collectorsAPI
	next       http.HandlerFunc
}

// ServeHTTP проверяет сборщик и передает ID его площадки в контексте.
func (h collectorAuthentication) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	token, ok := BearerToken(r)
	if !ok {
		WriteError(w, http.StatusUnauthorized, CodeUnauthorized)
		return
	}

	found, err := h.collectors.Resolve(r.Context(), token)
	if err != nil {
		if errors.Is(err, service.ErrCollectorNotFound) {
			WriteError(w, http.StatusUnauthorized, CodeUnauthorized)
		} else {
			WriteAppError(w, r, err)
		}
		return
	}

	ctx := context.WithValue(r.Context(), platformIDKey{}, found.PlatformID)
	h.next(w, r.WithContext(ctx))
}
