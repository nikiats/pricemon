package model

import (
	"errors"
	"strings"
)

const maxNameLength = 200

var ErrInvalidName = errors.New("invalid name")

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
