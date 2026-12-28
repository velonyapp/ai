package vo

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrBaseModelEmpty            = errors.New("base model must not be empty")
	ErrBaseModelTooLong          = errors.New("base model must not exceed 255 characters")
	ErrBaseModelInvalidCharacter = errors.New("base model contains invalid characters")
)

type BaseModel struct {
	value string
}

func NewBaseModel(value string) (BaseModel, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return BaseModel{}, ErrBaseModelEmpty
	}

	if !utf8.ValidString(value) {
		return BaseModel{}, ErrBaseModelInvalidCharacter
	}

	if utf8.RuneCountInString(value) > 255 {
		return BaseModel{}, ErrBaseModelTooLong
	}

	for _, r := range value {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return BaseModel{}, ErrBaseModelInvalidCharacter
		}
	}

	return BaseModel{value: value}, nil
}

func (m BaseModel) String() string {
	return m.value
}

func (m BaseModel) Equal(other BaseModel) bool {
	return m.value == other.value
}
