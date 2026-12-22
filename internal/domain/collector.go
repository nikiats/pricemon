package domain

import (
	"time"

	"github.com/google/uuid"
)

// Collector представляет сборщик предложений, привязанный к площадке.
type Collector struct {
	ID         string
	PlatformID uuid.UUID
	Name       Name
	CreatedAt  time.Time
}

// CollectorWithKey содержит сборщик и выданный ему ключ доступа.
type CollectorWithKey struct {
	Collector
	APIKey string
}
