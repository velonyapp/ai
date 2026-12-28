package vo

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrAliasEmpty            = errors.New("alias must not be empty")
	ErrAliasTooLong          = errors.New("alias must not exceed 100 characters")
	ErrAliasInvalidCharacter = errors.New("alias contains invalid characters")
)

type Alias struct {
	value string
}

func NewAlias(value string) (Alias, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return Alias{}, ErrAliasEmpty
	}

	if !utf8.ValidString(value) {
		return Alias{}, ErrAliasInvalidCharacter
	}

	if utf8.RuneCountInString(value) > 100 {
		return Alias{}, ErrAliasTooLong
	}

	for _, r := range value {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return Alias{}, ErrAliasInvalidCharacter
		}
	}

	return Alias{value: value}, nil
}

func (a Alias) String() string {
	return a.value
}

func (a Alias) Equal(other Alias) bool {
	return a.value == other.value
}
