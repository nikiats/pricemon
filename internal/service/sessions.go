package service

import (
	"context"
	"errors"
	"time"

	"pricemon/internal/domain"
	"pricemon/internal/repository/postgres"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidSession = errors.New("invalid credentials or session")

// tokenStore определяет методы отзыва и проверки токенов сессий.
type tokenStore interface {
	GetUser(context.Context, string) (domain.User, error)
	RevokeToken(context.Context, string, time.Time) error
	IsTokenRevoked(context.Context, string) (bool, error)
}

// Sessions выполняет вход администратора и проверку его сессий.
type Sessions struct {
	repo   tokenStore
	secret []byte
	ttl    time.Duration
}

// NewSessions создает сервис сессий с хранилищем пользователей и временем жизни токена.
func NewSessions(repo tokenStore, secret string, ttl time.Duration) *Sessions {
	return &Sessions{repo: repo, secret: []byte(secret), ttl: ttl}
}

// Login проверяет учетные данные администратора и выдает токен сессии.
// Вместе с токеном возвращает время его жизни в секундах.
func (s *Sessions) Login(ctx context.Context, login, password string) (string, int64, error) {
	user, err := s.repo.GetUser(ctx, login)
	if errors.Is(err, postgres.ErrNotFound) {
		return "", 0, ErrInvalidSession
	}
	if err != nil {
		return "", 0, err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return "", 0, ErrInvalidSession
	}
	now := time.Now()
	claims := jwt.RegisteredClaims{Subject: user.Login, ID: uuid.NewString(), IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl))}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
	return token, int64(s.ttl.Seconds()), err
}

// Authorize проверяет токен сессии и отсутствие его отзыва.
// При успешной проверке возвращает данные токена.
func (s *Sessions) Authorize(ctx context.Context, token string) (*jwt.RegisteredClaims, error) {
	claims := &jwt.RegisteredClaims{}
	_, err := jwt.ParseWithClaims(
		token,
		claims,
		s.signingKey,
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil || claims.ID == "" || claims.Subject == "" {
		return nil, ErrInvalidSession
	}
	_, err = s.repo.GetUser(ctx, claims.Subject)
	if errors.Is(err, postgres.ErrNotFound) {
		return nil, ErrInvalidSession
	}
	if err != nil {
		return nil, err
	}
	revoked, err := s.repo.IsTokenRevoked(ctx, claims.ID)
	if err != nil {
		return nil, err
	}
	if revoked {
		return nil, ErrInvalidSession
	}
	return claims, nil
}

// signingKey возвращает ключ для проверки подписи токена.
func (s *Sessions) signingKey(*jwt.Token) (any, error) {
	return s.secret, nil
}

// Logout отзывает токен сессии до истечения срока его действия.
func (s *Sessions) Logout(ctx context.Context, claims *jwt.RegisteredClaims) error {
	return s.repo.RevokeToken(ctx, claims.ID, claims.ExpiresAt.Time)
}
