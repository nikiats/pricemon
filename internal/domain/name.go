package domain

import (
	"strings"
)

const maxNameLength = 200

var ErrInvalidName = NewError(Invalid, "invalid_request", "invalid name")

// Name представляет проверенное имя предмета, площадки или сборщика.
type Name struct {
	value string
}

// NewName удаляет пробелы по краям и проверяет длину имени.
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
