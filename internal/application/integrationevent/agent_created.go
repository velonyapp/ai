package integrationevent

import "time"

var _ IntegrationEvent = (*AgentCreated)(nil)

type AgentCreated struct {
	BaseIntegrationEvent

	userID               string
	alias                string
	description          string
	internalSystemPrompt string
	externalSystemPrompt string
	visibility           string
	version              uint32
}

func NewAgentCreated(
	aggregateID string,
	occurTime time.Time,
	userID string,
	alias string,
	description string,
	internalSystemPrompt string,
	externalSystemPrompt string,
	visibility string,
	version uint32,
) AgentCreated {
	return AgentCreated{
		BaseIntegrationEvent: NewBaseIntegrationEvent(aggregateID, occurTime),

		userID:               userID,
		alias:                alias,
		description:          description,
		internalSystemPrompt: internalSystemPrompt,
		externalSystemPrompt: externalSystemPrompt,
		visibility:           visibility,
		version:              version,
	}
}

func (e AgentCreated) Type() string {
	return "ai.agent.created"
}

func (e AgentCreated) AggregateType() string {
	return "agent"
}

func (e AgentCreated) UserID() string {
	return e.userID
}

func (e AgentCreated) Alias() string {
	return e.alias
}

func (e AgentCreated) Description() string {
	return e.description
}

func (e AgentCreated) InternalSystemPrompt() string {
	return e.internalSystemPrompt
}

func (e AgentCreated) ExternalSystemPrompt() string {
	return e.externalSystemPrompt
}

func (e AgentCreated) Visibility() string {
	return e.visibility
}

func (e AgentCreated) Version() uint32 {
	return e.version
}
