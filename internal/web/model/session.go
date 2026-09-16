package model

import "time"

type Session struct {
	AccessToken string
	ExpiresIn   int64
}

type Principal struct {
	UserID    string
	TokenID   string
	ExpiresAt time.Time
}
