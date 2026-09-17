package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"pricemon/internal/apperr"
	"pricemon/internal/web/model"
	"pricemon/internal/web/repository"
)

var (
	ErrEmailTaken         = apperr.New(apperr.Conflict, "email_taken", "email already taken")
	ErrInvalidCredentials = apperr.New(apperr.Unauthorized, "invalid_credentials", "invalid email or password")
	ErrInvalidToken       = apperr.New(apperr.Unauthorized, "unauthorized", "invalid or revoked token")
	ErrUnknownUser        = apperr.New(apperr.Unauthorized, "unauthorized", "user no longer exists")
)

type userRepository interface {
	Create(ctx context.Context, email, passwordHash string) (model.User, error)
	GetByEmail(ctx context.Context, email string) (model.User, error)
	GetByID(ctx context.Context, id string) (model.User, error)

	RevokeToken(ctx context.Context, id string, expiresAt time.Time) error
	IsTokenRevoked(ctx context.Context, id string) (bool, error)
}

type Service struct {
	users          userRepository
	jwtSecret      []byte
	accessTokenTTL time.Duration
	bcryptCost     int
}

func New(users userRepository, jwtSecret []byte, accessTokenTTL time.Duration, bcryptCost int) *Service {
	return &Service{
		users:          users,
		jwtSecret:      jwtSecret,
		accessTokenTTL: accessTokenTTL,
		bcryptCost:     bcryptCost,
	}
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func (s *Service) CreateUser(ctx context.Context, email string, password string) (model.User, error) {
	hash, err := hashPassword(password, s.bcryptCost)
	if err != nil {
		return model.User{}, fmt.Errorf("hash password: %w", err)
	}

	user, err := s.users.Create(ctx, normalizeEmail(email), hash)
	switch {
	case errors.Is(err, repository.ErrDuplicate):
		return model.User{}, ErrEmailTaken
	case err != nil:
		return model.User{}, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}

func (s *Service) Authenticate(ctx context.Context, email string, password string) (model.Session, error) {
	user, err := s.users.GetByEmail(ctx, normalizeEmail(email))
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return model.Session{}, ErrInvalidCredentials
	case err != nil:
		return model.Session{}, fmt.Errorf("get user by email: %w", err)
	}

	if !verifyPassword(password, user.PasswordHash) {
		return model.Session{}, ErrInvalidCredentials
	}

	session, err := s.issueToken(user.ID)
	if err != nil {
		return model.Session{}, fmt.Errorf("issue token: %w", err)
	}

	return session, nil
}

func (s *Service) User(ctx context.Context, userID string) (model.User, error) {
	user, err := s.users.GetByID(ctx, userID)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return model.User{}, ErrUnknownUser
	case err != nil:
		return model.User{}, fmt.Errorf("get user by id: %w", err)
	}

	return user, nil
}
