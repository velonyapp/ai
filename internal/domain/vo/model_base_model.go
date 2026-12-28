package vo

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrModelBaseModelEmpty            = errors.New("model base model must not be empty")
	ErrModelBaseModelTooLong          = errors.New("model base model must not exceed 255 characters")
	ErrModelBaseModelInvalidCharacter = errors.New("model base model contains invalid characters")
)

type ModelBaseModel struct {
	value string
}

func NewModelBaseModel(value string) (ModelBaseModel, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return ModelBaseModel{}, ErrModelBaseModelEmpty
	}

	if !utf8.ValidString(value) {
		return ModelBaseModel{}, ErrModelBaseModelInvalidCharacter
	}

	if utf8.RuneCountInString(value) > 255 {
		return ModelBaseModel{}, ErrModelBaseModelTooLong
	}

	for _, r := range value {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return ModelBaseModel{}, ErrModelBaseModelInvalidCharacter
		}
	}

	return ModelBaseModel{value: value}, nil
}

func (m ModelBaseModel) String() string {
	return m.value
}

func (m ModelBaseModel) Equal(other ModelBaseModel) bool {
	return m.value == other.value
}
