package event

import (
	"time"

	"github.com/velonyapp/ai/internal/domain/vo"
)

var _ DomainEvent = (*AgentCreated)(nil)

type AgentCreated struct {
	BaseDomainEvent

	userID               vo.UserID
	alias                vo.AgentAlias
	description          vo.AgentDescription
	internalSystemPrompt vo.AgentInternalSystemPrompt
	externalSystemPrompt vo.AgentExternalSystemPrompt
	createTime           time.Time
	version              uint32
}

func NewAgentCreated(
	agentID vo.AgentID,
	userID vo.UserID,
	alias vo.AgentAlias,
	description vo.AgentDescription,
	internalSystemPrompt vo.AgentInternalSystemPrompt,
	externalSystemPrompt vo.AgentExternalSystemPrompt,
	createTime time.Time,
	version uint32,
) AgentCreated {
	return AgentCreated{
		BaseDomainEvent: NewBaseDomainEvent(agentID.String()),

		userID:               userID,
		alias:                alias,
		description:          description,
		internalSystemPrompt: internalSystemPrompt,
		externalSystemPrompt: externalSystemPrompt,
		createTime:           createTime,
		version:              version,
	}
}

func (e AgentCreated) UserID() vo.UserID {
	return e.userID
}

func (e AgentCreated) Alias() vo.AgentAlias {
	return e.alias
}

func (e AgentCreated) Description() vo.AgentDescription {
	return e.description
}

func (e AgentCreated) InternalSystemPrompt() vo.AgentInternalSystemPrompt {
	return e.internalSystemPrompt
}

func (e AgentCreated) ExternalSystemPrompt() vo.AgentExternalSystemPrompt {
	return e.externalSystemPrompt
}

func (e AgentCreated) CreateTime() time.Time {
	return e.createTime
}

func (e AgentCreated) Version() uint32 {
	return e.version
}
