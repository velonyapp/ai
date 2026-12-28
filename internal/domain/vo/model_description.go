package vo

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrModelDescriptionTooLong          = errors.New("model description must not exceed 2000 characters")
	ErrModelDescriptionInvalidCharacter = errors.New("model description contains invalid characters")
)

type ModelDescription struct {
	value string
}

func NewModelDescription(value string) (ModelDescription, error) {
	value = strings.TrimSpace(value)

	if !utf8.ValidString(value) {
		return ModelDescription{}, ErrModelDescriptionInvalidCharacter
	}

	if utf8.RuneCountInString(value) > 2000 {
		return ModelDescription{}, ErrModelDescriptionTooLong
	}

	for _, r := range value {
		if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' {
			return ModelDescription{}, ErrModelDescriptionInvalidCharacter
		}
	}

	return ModelDescription{value: value}, nil
}

func (d ModelDescription) String() string {
	return d.value
}

func (d ModelDescription) Equal(other ModelDescription) bool {
	return d.value == other.value
}
