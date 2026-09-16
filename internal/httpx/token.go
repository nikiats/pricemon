package httpx

import (
	"crypto/subtle"
	"strings"
)

const ActorHeader = "X-Actor-Id"

type ServiceTokens [][]byte

func NewServiceTokens(values []string) ServiceTokens {
	tokens := make(ServiceTokens, 0, len(values))
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			tokens = append(tokens, []byte(value))
		}
	}

	return tokens
}

func (t ServiceTokens) Match(candidate string) bool {
	value := []byte(candidate)

	var matched int
	for _, token := range t {
		matched |= subtle.ConstantTimeCompare(value, token)
	}

	return matched == 1
}
