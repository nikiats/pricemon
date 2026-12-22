package domain

import (
	"time"
)

var (
	ErrInvalidSide  = NewError(Invalid, "invalid_request", "invalid offer side")
	ErrInvalidPrice = NewError(Invalid, "invalid_request", "invalid price")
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

// Offer содержит цену и имя предмета для установки предложения на площадке.
// Имя требуется при первой загрузке SKU.
type Offer struct {
	OfferKey
	Name  string
	Price int64
}

// NewOffer создает предложение, проверяя, что цена не отрицательна.
func NewOffer(key OfferKey, price int64) (Offer, error) {
	if price < 0 {
		return Offer{}, ErrInvalidPrice
	}

	return Offer{OfferKey: key, Price: price}, nil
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
	Side   Side
	Price  int64
	Delete bool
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
