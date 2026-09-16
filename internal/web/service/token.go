package service

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"pricemon/internal/web/model"
)

type claims struct {
	UserID string `json:"userId"`
	jwt.RegisteredClaims
}

func (s *Service) issueToken(userID string) (model.Session, error) {
	now := time.Now()

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        uuid.NewString(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.accessTokenTTL)),
		},
	}).SignedString(s.jwtSecret)
	if err != nil {
		return model.Session{}, err
	}

	return model.Session{
		AccessToken: token,
		ExpiresIn:   int64(s.accessTokenTTL.Seconds()),
	}, nil
}

func (s *Service) parseToken(token string) (model.Principal, error) {
	var c claims

	_, err := jwt.ParseWithClaims(token, &c, func(*jwt.Token) (any, error) {
		return s.jwtSecret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		return model.Principal{}, fmt.Errorf("parse token: %w", err)
	}

	if c.ID == "" || c.ExpiresAt == nil {
		return model.Principal{}, ErrInvalidToken
	}

	return model.Principal{
		UserID:    c.UserID,
		TokenID:   c.ID,
		ExpiresAt: c.ExpiresAt.Time,
	}, nil
}
