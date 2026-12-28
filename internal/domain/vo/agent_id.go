package vo

import (
	"errors"

	"github.com/google/uuid"
)

type AgentID struct {
	value string
}

var (
	ErrAgentIDInvalid = errors.New("invalid agent ID")
)

func NewAgentID(value string) (AgentID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return AgentID{}, ErrAgentIDInvalid
	}

	return AgentID{value: id.String()}, nil
}

func GenerateAgentID() AgentID {
	return AgentID{
		value: uuid.Must(uuid.NewV7()).String(),
	}
}

func (id AgentID) String() string {
	return id.value
}

func (id AgentID) Equal(other AgentID) bool {
	return id.value == other.value
}
