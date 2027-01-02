package event

import (
	"time"

	"github.com/velonyapp/ai/internal/domain/vo"
)

var _ DomainEvent = (*AgentUpdated)(nil)

type AgentUpdated struct {
	BaseDomainEvent

	alias                vo.Alias
	description          vo.Description
	internalSystemPrompt vo.SystemPrompt
	externalSystemPrompt vo.SystemPrompt
	visibility           vo.Visibility
	updateTime           time.Time
	version              uint32
}

func NewAgentUpdated(
	agentID vo.AgentID,
	alias vo.Alias,
	description vo.Description,
	internalSystemPrompt vo.SystemPrompt,
	externalSystemPrompt vo.SystemPrompt,
	visibility vo.Visibility,
	updateTime time.Time,
	version uint32,
) AgentUpdated {
	return AgentUpdated{
		BaseDomainEvent: NewBaseDomainEvent(agentID.String()),

		alias:                alias,
		description:          description,
		internalSystemPrompt: internalSystemPrompt,
		externalSystemPrompt: externalSystemPrompt,
		visibility:           visibility,
		updateTime:           updateTime,
		version:              version,
	}
}

func (e AgentUpdated) Alias() vo.Alias {
	return e.alias
}

func (e AgentUpdated) Description() vo.Description {
	return e.description
}

func (e AgentUpdated) InternalSystemPrompt() vo.SystemPrompt {
	return e.internalSystemPrompt
}

func (e AgentUpdated) ExternalSystemPrompt() vo.SystemPrompt {
	return e.externalSystemPrompt
}

func (e AgentUpdated) Visibility() vo.Visibility {
	return e.visibility
}

func (e AgentUpdated) UpdateTime() time.Time {
	return e.updateTime
}

func (e AgentUpdated) Version() uint32 {
	return e.version
}
