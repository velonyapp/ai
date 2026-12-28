package vo

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrAPIKeyEmpty            = errors.New("API key must not be empty")
	ErrAPIKeyTooLong          = errors.New("API key must not exceed 512 bytes")
	ErrAPIKeyInvalidCharacter = errors.New("API key contains invalid characters")
)

type APIKey struct {
	value string
}

func NewAPIKey(value string) (APIKey, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return APIKey{}, ErrAPIKeyEmpty
	}

	if !utf8.ValidString(value) {
		return APIKey{}, ErrAPIKeyInvalidCharacter
	}

	if len(value) > 512 {
		return APIKey{}, ErrAPIKeyTooLong
	}

	for _, r := range value {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return APIKey{}, ErrAPIKeyInvalidCharacter
		}
	}

	return APIKey{value: value}, nil
}

func (k APIKey) String() string {
	return k.value
}

func (k APIKey) Equal(other APIKey) bool {
	return k.value == other.value
}
