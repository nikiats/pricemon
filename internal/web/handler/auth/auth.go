package auth

import (
	"context"
	"net/http"

	"pricemon/internal/httpx"
	"pricemon/internal/web/model"
)

type principalKey struct{}

type Service interface {
	AuthorizeToken(ctx context.Context, token string) (model.Principal, error)
	User(ctx context.Context, id string) (model.User, error)
}

type Middleware struct {
	service Service
}

func New(service Service) *Middleware {
	return &Middleware{service: service}
}

func (m *Middleware) Authorized(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := httpx.BearerToken(r)
		if !ok {
			httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeUnauthorized)
			return
		}

		principal, err := m.service.AuthorizeToken(r.Context(), token)
		if err != nil {
			httpx.WriteAppError(w, r, err)
			return
		}

		ctx := context.WithValue(r.Context(), principalKey{}, principal)
		next(w, r.WithContext(httpx.WithActor(ctx, principal.UserID)))
	}
}

func (m *Middleware) Admin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		principal, _ := Principal(r.Context())

		user, err := m.service.User(r.Context(), principal.UserID)
		if err != nil {
			httpx.WriteAppError(w, r, err)
			return
		}
		if !user.HasAdminPrivilege {
			httpx.WriteError(w, http.StatusForbidden, httpx.CodeForbidden)
			return
		}

		next(w, r)
	}
}

func Principal(ctx context.Context) (model.Principal, bool) {
	principal, ok := ctx.Value(principalKey{}).(model.Principal)
	return principal, ok
}
