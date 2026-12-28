package vo

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrDisplayNameEmpty            = errors.New("display name must not be empty")
	ErrDisplayNameTooLong          = errors.New("display name must not exceed 100 characters")
	ErrDisplayNameInvalidCharacter = errors.New("display name contains invalid characters")
)

type DisplayName struct {
	value string
}

func NewDisplayName(value string) (DisplayName, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return DisplayName{}, ErrDisplayNameEmpty
	}

	if !utf8.ValidString(value) {
		return DisplayName{}, ErrDisplayNameInvalidCharacter
	}

	if utf8.RuneCountInString(value) > 100 {
		return DisplayName{}, ErrDisplayNameTooLong
	}

	for _, r := range value {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return DisplayName{}, ErrDisplayNameInvalidCharacter
		}
	}

	return DisplayName{value: value}, nil
}

func (n DisplayName) String() string {
	return n.value
}

func (n DisplayName) Equal(other DisplayName) bool {
	return n.value == other.value
}
