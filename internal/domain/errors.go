package domain

import "errors"

// Kind определяет категорию ошибки приложения.
type Kind int

const (
	Internal Kind = iota
	Invalid
	Unauthorized
	Forbidden
	NotFound
	Conflict
)

// Error содержит категорию, код и описание ошибки приложения.
type Error struct {
	kind    Kind
	code    string
	message string
}

// NewError создает ошибку приложения с указанной категорией и кодом.
func NewError(kind Kind, code, message string) *Error {
	return &Error{kind: kind, code: code, message: message}
}

func (e *Error) Error() string {
	return e.message
}

func (e *Error) Kind() Kind {
	return e.kind
}

func (e *Error) Code() string {
	return e.code
}

// From ищет ошибку приложения в цепочке ошибок.
func From(err error) (*Error, bool) {
	var target *Error
	if errors.As(err, &target) {
		return target, true
	}

	return nil, false
}
