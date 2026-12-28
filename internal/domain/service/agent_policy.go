package service

import (
	"errors"

	"github.com/velonyapp/ai/internal/domain/entity"
	"github.com/velonyapp/ai/internal/domain/vo"
)

var (
	ErrCannotUpdateAgent = errors.New("cannot update agent")
	ErrCannotDeleteAgent = errors.New("cannot delete agent")
)

type AgentPolicy struct{}

func NewAgentPolicy() *AgentPolicy {
	return &AgentPolicy{}
}

func (p *AgentPolicy) CanUpdate(actorID vo.UserID, agent *entity.Agent) error {
	if agent.UserID().Equal(actorID) {
		return nil
	}

	return ErrCannotUpdateAgent
}

func (p *AgentPolicy) CanDelete(actorID vo.UserID, agent *entity.Agent) error {
	if agent.UserID().Equal(actorID) {
		return nil
	}

	return ErrCannotDeleteAgent
}

