package http

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
)

const (
	CodeInvalidJSON    = "invalid_json"
	CodeInvalidRequest = "invalid_request"
	CodeUnauthorized   = "unauthorized"
	CodeForbidden      = "forbidden"
	CodeNotFound       = "not_found"
	CodeInternalError  = "internal_error"
)

// Error представляет ошибку в ответе HTTP API.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// WriteJSON записывает тело ответа в формате JSON с указанным статусом.
func WriteJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// WriteError записывает ответ с кодом и описанием HTTP-ошибки.
func WriteError(w http.ResponseWriter, status int, code string) {
	if status == http.StatusUnauthorized {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}
	WriteJSON(w, status, Error{Code: code, Message: http.StatusText(status)})
}

// DecodeJSON разбирает тело запроса с ограничением размера и без неизвестных полей.
// При ошибке записывает ответ и возвращает false.
func DecodeJSON(w http.ResponseWriter, r *http.Request, maxBytes int64, body any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBytes))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(body); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			WriteError(w, http.StatusRequestEntityTooLarge, CodeInvalidJSON)
		} else {
			WriteError(w, http.StatusBadRequest, CodeInvalidJSON)
		}
		return false
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			WriteError(w, http.StatusRequestEntityTooLarge, CodeInvalidJSON)
		} else {
			WriteError(w, http.StatusBadRequest, CodeInvalidJSON)
		}
		return false
	}

	return true
}

// BearerToken извлекает токен из заголовка Authorization.
func BearerToken(r *http.Request) (string, bool) {
	parts := strings.Fields(r.Header.Get("Authorization"))
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", false
	}

	return parts[1], true
}

// Page содержит ограничение и смещение для чтения страницы записей.
type Page struct {
	Limit  int32
	Offset int32
}

// RequestedPage разбирает limit и offset из запроса и проверяет ограничение размера страницы.
func RequestedPage(r *http.Request, defaultLimit, maxLimit int32) (Page, bool) {
	limit, ok := queryInt32(r, "limit", defaultLimit)
	if !ok || limit > maxLimit {
		return Page{}, false
	}

	offset, ok := queryInt32(r, "offset", 0)
	if !ok {
		return Page{}, false
	}

	return Page{Limit: limit, Offset: offset}, true
}

// queryInt32 считывает неотрицательный параметр запроса или возвращает значение по умолчанию.
func queryInt32(r *http.Request, name string, fallback int32) (int32, bool) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return fallback, true
	}

	value, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || value < 0 {
		return 0, false
	}

	return int32(value), true
}
