package vo

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrAgentDescriptionTooLong          = errors.New("agent description must not exceed 2000 characters")
	ErrAgentDescriptionInvalidCharacter = errors.New("agent description contains invalid characters")
)

type AgentDescription struct {
	value string
}

func NewAgentDescription(value string) (AgentDescription, error) {
	value = strings.TrimSpace(value)

	if !utf8.ValidString(value) {
		return AgentDescription{}, ErrAgentDescriptionInvalidCharacter
	}

	if utf8.RuneCountInString(value) > 2000 {
		return AgentDescription{}, ErrAgentDescriptionTooLong
	}

	for _, r := range value {
		if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' {
			return AgentDescription{}, ErrAgentDescriptionInvalidCharacter
		}
	}

	return AgentDescription{value: value}, nil
}

func (d AgentDescription) String() string {
	return d.value
}

func (d AgentDescription) Equal(other AgentDescription) bool {
	return d.value == other.value
}
