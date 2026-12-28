package vo

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrModelAPIKeyEmpty            = errors.New("model API key must not be empty")
	ErrModelAPIKeyTooLong          = errors.New("model API key must not exceed 512 bytes")
	ErrModelAPIKeyInvalidCharacter = errors.New("model API key contains invalid characters")
)

type ModelAPIKey struct {
	value string
}

func NewModelAPIKey(value string) (ModelAPIKey, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return ModelAPIKey{}, ErrModelAPIKeyEmpty
	}

	if !utf8.ValidString(value) {
		return ModelAPIKey{}, ErrModelAPIKeyInvalidCharacter
	}

	if len(value) > 512 {
		return ModelAPIKey{}, ErrModelAPIKeyTooLong
	}

	for _, r := range value {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return ModelAPIKey{}, ErrModelAPIKeyInvalidCharacter
		}
	}

	return ModelAPIKey{value: value}, nil
}

func (k ModelAPIKey) String() string {
	return k.value
}

func (k ModelAPIKey) Equal(other ModelAPIKey) bool {
	return k.value == other.value
}
