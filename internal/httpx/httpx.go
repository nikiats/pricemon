package httpx

import (
	"encoding/json"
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

type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func WriteJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func WriteError(w http.ResponseWriter, status int, code string) {
	WriteJSON(w, status, Error{Code: code, Message: http.StatusText(status)})
}

func DecodeJSON(w http.ResponseWriter, r *http.Request, maxBytes int64, body any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBytes))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(body); err != nil {
		WriteError(w, http.StatusUnprocessableEntity, CodeInvalidJSON)
		return false
	}

	return true
}

func BearerToken(r *http.Request) (string, bool) {
	parts := strings.Fields(r.Header.Get("Authorization"))
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", false
	}

	return parts[1], true
}

func PathID(r *http.Request, name string) (int64, bool) {
	value, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || value < 1 {
		return 0, false
	}

	return value, true
}

func OptionalQueryID(r *http.Request, name string) (int64, bool) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return 0, true
	}

	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value < 1 {
		return 0, false
	}

	return value, true
}

type Page struct {
	Limit  int32
	Offset int32
}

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
