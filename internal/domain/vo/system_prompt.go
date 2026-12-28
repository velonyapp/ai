package vo

import (
	"errors"
	"unicode"
	"unicode/utf8"
)

var (
	ErrSystemPromptTooLong          = errors.New("system prompt must not exceed 65536 characters")
	ErrSystemPromptInvalidCharacter = errors.New("system prompt contains invalid characters")
)

type SystemPrompt struct {
	value string
}

func NewSystemPrompt(value string) (SystemPrompt, error) {
	if !utf8.ValidString(value) {
		return SystemPrompt{}, ErrSystemPromptInvalidCharacter
	}

	if utf8.RuneCountInString(value) > 65536 {
		return SystemPrompt{}, ErrSystemPromptTooLong
	}

	for _, r := range value {
		if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' {
			return SystemPrompt{}, ErrSystemPromptInvalidCharacter
		}
	}

	return SystemPrompt{value: value}, nil
}

func (p SystemPrompt) String() string {
	return p.value
}

func (p SystemPrompt) Equal(other SystemPrompt) bool {
	return p.value == other.value
}
