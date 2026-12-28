package vo

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrDescriptionTooLong          = errors.New("description must not exceed 2000 characters")
	ErrDescriptionInvalidCharacter = errors.New("description contains invalid characters")
)

type Description struct {
	value string
}

func NewDescription(value string) (Description, error) {
	value = strings.TrimSpace(value)

	if !utf8.ValidString(value) {
		return Description{}, ErrDescriptionInvalidCharacter
	}

	if utf8.RuneCountInString(value) > 2000 {
		return Description{}, ErrDescriptionTooLong
	}

	for _, r := range value {
		if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' {
			return Description{}, ErrDescriptionInvalidCharacter
		}
	}

	return Description{value: value}, nil
}

func (d Description) String() string {
	return d.value
}

func (d Description) Equal(other Description) bool {
	return d.value == other.value
}
