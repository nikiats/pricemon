package domain

import "strings"

var ErrInvalidSKU = NewError(Invalid, "invalid_request", "invalid sku")

// Item представляет предмет с общим SKU для сравнения предложений между площадками.
type Item struct {
	ID int64
	// SKU представляет артикул предмета для однозначной идентификации.
	// Может содержать характеристики, соединенные некоторым образом в строку.
	SKU string
}

// ParseSKU удаляет пробелы по краям и проверяет длину SKU.
func ParseSKU(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || len([]rune(value)) > 200 {
		return "", ErrInvalidSKU
	}
	return value, nil
}
