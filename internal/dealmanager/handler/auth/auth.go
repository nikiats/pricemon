package auth

import (
	"context"
	"net/http"

	"pricemon/internal/dealmanager/model"
	"pricemon/internal/httpx"
)

type executorIDKey struct{}

type Service interface {
	ResolveExecutor(ctx context.Context, apiKey string) (model.Executor, error)
}

type Middleware struct {
	service Service
	tokens  httpx.ServiceTokens
}

func New(service Service, tokens httpx.ServiceTokens) *Middleware {
	return &Middleware{service: service, tokens: tokens}
}

func (m *Middleware) Executor(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := httpx.BearerToken(r)
		if !ok {
			httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeUnauthorized)
			return
		}

		executor, err := m.service.ResolveExecutor(r.Context(), token)
		if err != nil {
			httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), executorIDKey{}, executor.ID)
		next(w, r.WithContext(httpx.WithActor(ctx, executor.Name.String())))
	}
}

func (m *Middleware) Service(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := httpx.BearerToken(r)
		if !ok {
			httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeUnauthorized)
			return
		}

		if !m.tokens.Match(token) {
			httpx.WriteError(w, http.StatusForbidden, httpx.CodeForbidden)
			return
		}

		ctx := r.Context()
		if actor := r.Header.Get(httpx.ActorHeader); actor != "" {
			ctx = httpx.WithActor(ctx, actor)
		}

		next(w, r.WithContext(ctx))
	}
}

func ExecutorID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(executorIDKey{}).(string)
	return id, ok
}
