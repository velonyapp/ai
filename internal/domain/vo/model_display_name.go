package vo

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrModelDisplayNameEmpty            = errors.New("model display name must not be empty")
	ErrModelDisplayNameTooLong          = errors.New("model display name must not exceed 100 characters")
	ErrModelDisplayNameInvalidCharacter = errors.New("model display name contains invalid characters")
)

type ModelDisplayName struct {
	value string
}

func NewModelDisplayName(value string) (ModelDisplayName, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return ModelDisplayName{}, ErrModelDisplayNameEmpty
	}

	if !utf8.ValidString(value) {
		return ModelDisplayName{}, ErrModelDisplayNameInvalidCharacter
	}

	if utf8.RuneCountInString(value) > 100 {
		return ModelDisplayName{}, ErrModelDisplayNameTooLong
	}

	for _, r := range value {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return ModelDisplayName{}, ErrModelDisplayNameInvalidCharacter
		}
	}

	return ModelDisplayName{value: value}, nil
}

func (n ModelDisplayName) String() string {
	return n.value
}

func (n ModelDisplayName) Equal(other ModelDisplayName) bool {
	return n.value == other.value
}
