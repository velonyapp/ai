package vo

import "errors"

var (
	ErrAgentPromptVisibilityInvalid = errors.New("invalid agent prompt visibility")
)

type AgentPromptVisibility string

const (
	AgentPromptVisibilityPrivate AgentPromptVisibility = "PRIVATE"
	AgentPromptVisibilityPublic  AgentPromptVisibility = "PUBLIC"
)

func NewAgentPromptVisibility(value string) (AgentPromptVisibility, error) {
	visibility := AgentPromptVisibility(value)

	switch visibility {
	case AgentPromptVisibilityPrivate,
		AgentPromptVisibilityPublic:
		return visibility, nil
	default:
		return "", ErrAgentPromptVisibilityInvalid
	}
}

func (v AgentPromptVisibility) String() string {
	return string(v)
}

func (v AgentPromptVisibility) Equal(other AgentPromptVisibility) bool {
	return v == other
}
