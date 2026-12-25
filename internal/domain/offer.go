package domain

import (
	"time"
)

var (
	ErrInvalidSide     = NewError(Invalid, "invalid_request", "invalid offer side")
	ErrInvalidPrice    = NewError(Invalid, "invalid_request", "invalid price")
	ErrInvalidQuantity = NewError(Invalid, "invalid_request", "invalid quantity")
)

// Side определяет сторону предложения: покупку или продажу.
type Side string

const (
	SideBuy  Side = "buy"
	SideSell Side = "sell"
)

// ParseSide проверяет и возвращает сторону предложения.
func ParseSide(value string) (Side, error) {
	switch side := Side(value); side {
	case SideBuy, SideSell:
		return side, nil
	default:
		return "", ErrInvalidSide
	}
}

// OfferKey определяет предложение по SKU предмета и стороне.
type OfferKey struct {
	SKU  string
	Side Side
}

// Offer содержит предложение с ценой для установки на площадке.
type Offer struct {
	OfferKey
	Price    int64
	Quantity *int64
}

// NewOffer создает предложение, проверяя, что цена не отрицательна.
func NewOffer(key OfferKey, price int64, quantity *int64) (Offer, error) {
	if price < 0 {
		return Offer{}, ErrInvalidPrice
	}

	if quantity != nil && *quantity <= 0 {
		return Offer{}, ErrInvalidQuantity
	}
	if quantity == nil {
		defaultQuantity := int64(1)
		quantity = &defaultQuantity
	}
	return Offer{OfferKey: key, Price: price, Quantity: quantity}, nil
}

// PlatformOffer содержит предложение площадки и время его обновления.
type PlatformOffer struct {
	Platform  Platform
	Side      Side
	Price     int64
	UpdatedAt time.Time
}

// OfferChange описывает установку цены или удаление предложения предмета.
type OfferChange struct {
	Side     Side
	Price    int64
	Quantity *int64
	Delete   bool
}

// OfferChanges содержит предложения для установки и ключи предложений для удаления.
type OfferChanges struct {
	Set    []Offer
	Delete []OfferKey
}

// OfferBatchResult содержит количество созданных, замененных и удаленных предложений.
type OfferBatchResult struct {
	Created  int
	Replaced int
	Deleted  int
}
