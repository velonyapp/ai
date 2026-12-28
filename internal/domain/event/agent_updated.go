package event

import (
	"time"

	"github.com/velonyapp/ai/internal/domain/vo"
)

var _ DomainEvent = (*AgentUpdated)(nil)

type AgentUpdated struct {
	BaseDomainEvent

	alias                vo.AgentAlias
	description          vo.AgentDescription
	internalSystemPrompt vo.AgentInternalSystemPrompt
	externalSystemPrompt vo.AgentExternalSystemPrompt
	updateTime           time.Time
	version              uint32
}

func NewAgentUpdated(
	agentID vo.AgentID,
	alias vo.AgentAlias,
	description vo.AgentDescription,
	internalSystemPrompt vo.AgentInternalSystemPrompt,
	externalSystemPrompt vo.AgentExternalSystemPrompt,
	updateTime time.Time,
	version uint32,
) AgentUpdated {
	return AgentUpdated{
		BaseDomainEvent: NewBaseDomainEvent(agentID.String()),

		alias:                alias,
		description:          description,
		internalSystemPrompt: internalSystemPrompt,
		externalSystemPrompt: externalSystemPrompt,
		updateTime:           updateTime,
		version:              version,
	}
}

func (e AgentUpdated) Alias() vo.AgentAlias {
	return e.alias
}

func (e AgentUpdated) Description() vo.AgentDescription {
	return e.description
}

func (e AgentUpdated) InternalSystemPrompt() vo.AgentInternalSystemPrompt {
	return e.internalSystemPrompt
}

func (e AgentUpdated) ExternalSystemPrompt() vo.AgentExternalSystemPrompt {
	return e.externalSystemPrompt
}

func (e AgentUpdated) UpdateTime() time.Time {
	return e.updateTime
}

func (e AgentUpdated) Version() uint32 {
	return e.version
}
