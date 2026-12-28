package vo

import (
	"errors"
	"unicode"
	"unicode/utf8"
)

var (
	ErrAgentInternalSystemPromptTooLong          = errors.New("agent internal system prompt must not exceed 65536 characters")
	ErrAgentInternalSystemPromptInvalidCharacter = errors.New("agent internal system prompt contains invalid characters")
)

type AgentInternalSystemPrompt struct {
	value string
}

func NewAgentInternalSystemPrompt(value string) (AgentInternalSystemPrompt, error) {
	if !utf8.ValidString(value) {
		return AgentInternalSystemPrompt{}, ErrAgentInternalSystemPromptInvalidCharacter
	}

	if utf8.RuneCountInString(value) > 65536 {
		return AgentInternalSystemPrompt{}, ErrAgentInternalSystemPromptTooLong
	}

	for _, r := range value {
		if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' {
			return AgentInternalSystemPrompt{}, ErrAgentInternalSystemPromptInvalidCharacter
		}
	}

	return AgentInternalSystemPrompt{value: value}, nil
}

func (p AgentInternalSystemPrompt) String() string {
	return p.value
}

func (p AgentInternalSystemPrompt) Equal(other AgentInternalSystemPrompt) bool {
	return p.value == other.value
}
