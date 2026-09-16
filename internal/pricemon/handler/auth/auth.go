package auth

import (
	"context"
	"net/http"

	"pricemon/internal/httpx"
	"pricemon/internal/pricemon/model"
)

type platformIDKey struct{}

type Service interface {
	ResolveCollector(ctx context.Context, apiKey string) (model.Collector, error)
}

type Middleware struct {
	service Service
	tokens  httpx.ServiceTokens
}

func New(service Service, tokens httpx.ServiceTokens) *Middleware {
	return &Middleware{service: service, tokens: tokens}
}

func (m *Middleware) Collector(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := httpx.BearerToken(r)
		if !ok {
			httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeUnauthorized)
			return
		}

		collector, err := m.service.ResolveCollector(r.Context(), token)
		if err != nil {
			httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeUnauthorized)
			return
		}

		next(w, r.WithContext(context.WithValue(r.Context(), platformIDKey{}, collector.PlatformID)))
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

func PlatformID(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(platformIDKey{}).(int64)
	return id, ok
}
