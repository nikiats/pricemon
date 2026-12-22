package domain

import "github.com/google/uuid"

// Platform представляет площадку, на которой собираются предложения.
type Platform struct {
	ID   uuid.UUID
	Name Name
}
