package model

import (
	"strings"

	"pricemon/internal/apperr"
)

const maxNameLength = 200

var ErrInvalidName = apperr.New(apperr.Invalid, "invalid_request", "invalid name")

type Name struct {
	value string
}

func NewName(value string) (Name, error) {
	value = strings.TrimSpace(value)
	if value == "" || len([]rune(value)) > maxNameLength {
		return Name{}, ErrInvalidName
	}

	return Name{value: value}, nil
}

func (n Name) String() string {
	return n.value
}
