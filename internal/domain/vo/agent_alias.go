package vo

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrAgentAliasEmpty            = errors.New("agent alias must not be empty")
	ErrAgentAliasTooLong          = errors.New("agent alias must not exceed 100 characters")
	ErrAgentAliasInvalidCharacter = errors.New("agent alias contains invalid characters")
)

type AgentAlias struct {
	value string
}

func NewAgentAlias(value string) (AgentAlias, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return AgentAlias{}, ErrAgentAliasEmpty
	}

	if !utf8.ValidString(value) {
		return AgentAlias{}, ErrAgentAliasInvalidCharacter
	}

	if utf8.RuneCountInString(value) > 100 {
		return AgentAlias{}, ErrAgentAliasTooLong
	}

	for _, r := range value {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return AgentAlias{}, ErrAgentAliasInvalidCharacter
		}
	}

	return AgentAlias{value: value}, nil
}

func (a AgentAlias) String() string {
	return a.value
}

func (a AgentAlias) Equal(other AgentAlias) bool {
	return a.value == other.value
}
