package vo

import (
	"errors"
	"unicode"
	"unicode/utf8"
)

var (
	ErrAgentExternalSystemPromptTooLong          = errors.New("agent external system prompt must not exceed 65536 characters")
	ErrAgentExternalSystemPromptInvalidCharacter = errors.New("agent external system prompt contains invalid characters")
)

type AgentExternalSystemPrompt struct {
	value string
}

func NewAgentExternalSystemPrompt(value string) (AgentExternalSystemPrompt, error) {
	if !utf8.ValidString(value) {
		return AgentExternalSystemPrompt{}, ErrAgentExternalSystemPromptInvalidCharacter
	}

	if utf8.RuneCountInString(value) > 65536 {
		return AgentExternalSystemPrompt{}, ErrAgentExternalSystemPromptTooLong
	}

	for _, r := range value {
		if unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' {
			return AgentExternalSystemPrompt{}, ErrAgentExternalSystemPromptInvalidCharacter
		}
	}

	return AgentExternalSystemPrompt{value: value}, nil
}

func (p AgentExternalSystemPrompt) String() string {
	return p.value
}

func (p AgentExternalSystemPrompt) Equal(other AgentExternalSystemPrompt) bool {
	return p.value == other.value
}
