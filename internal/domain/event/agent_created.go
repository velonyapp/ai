package event

import (
	"time"

	"github.com/velonyapp/ai/internal/domain/vo"
)

var _ DomainEvent = (*AgentCreated)(nil)

type AgentCreated struct {
	BaseDomainEvent

	userID               vo.UserID
	alias                vo.Alias
	description          vo.Description
	internalSystemPrompt vo.SystemPrompt
	externalSystemPrompt vo.SystemPrompt
	visibility           vo.Visibility
	createTime           time.Time
	version              uint32
}

func NewAgentCreated(
	agentID vo.AgentID,
	userID vo.UserID,
	alias vo.Alias,
	description vo.Description,
	internalSystemPrompt vo.SystemPrompt,
	externalSystemPrompt vo.SystemPrompt,
	visibility vo.Visibility,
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
		visibility:           visibility,
		createTime:           createTime,
		version:              version,
	}
}

func (e AgentCreated) UserID() vo.UserID {
	return e.userID
}

func (e AgentCreated) Alias() vo.Alias {
	return e.alias
}

func (e AgentCreated) Description() vo.Description {
	return e.description
}

func (e AgentCreated) InternalSystemPrompt() vo.SystemPrompt {
	return e.internalSystemPrompt
}

func (e AgentCreated) ExternalSystemPrompt() vo.SystemPrompt {
	return e.externalSystemPrompt
}

func (e AgentCreated) Visibility() vo.Visibility {
	return e.visibility
}

func (e AgentCreated) CreateTime() time.Time {
	return e.createTime
}

func (e AgentCreated) Version() uint32 {
	return e.version
}
