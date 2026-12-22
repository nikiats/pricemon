package domain

import "github.com/google/uuid"

// User содержит учетные данные пользователя приложения.
type User struct {
	ID           uuid.UUID
	Login        string
	PasswordHash string
}
