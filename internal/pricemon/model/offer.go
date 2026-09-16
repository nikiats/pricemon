package model

import (
	"time"

	"pricemon/internal/apperr"
)

var (
	ErrInvalidSide  = apperr.New(apperr.Invalid, "invalid_request", "invalid offer side")
	ErrInvalidPrice = apperr.New(apperr.Invalid, "invalid_request", "invalid price")
)

type Side string

const (
	SideBuy  Side = "buy"
	SideSell Side = "sell"
)

func ParseSide(value string) (Side, error) {
	switch side := Side(value); side {
	case SideBuy, SideSell:
		return side, nil
	default:
		return "", ErrInvalidSide
	}
}

type OfferKey struct {
	ItemName Name
	Side     Side
}

type Offer struct {
	OfferKey
	Price int64
}

func NewOffer(key OfferKey, price int64) (Offer, error) {
	if price < 0 {
		return Offer{}, ErrInvalidPrice
	}

	return Offer{OfferKey: key, Price: price}, nil
}

type PlatformOffer struct {
	Platform  Platform
	Side      Side
	Price     int64
	UpdatedAt time.Time
}

type OfferChange struct {
	Side   Side
	Price  int64
	Delete bool
}

type OfferChanges struct {
	Set    []Offer
	Delete []OfferKey
}

type OfferBatchResult struct {
	Created  int
	Replaced int
	Deleted  int
}
