package integrationevent

import "time"

var _ IntegrationEvent = (*AgentUpdated)(nil)

type AgentUpdated struct {
	BaseIntegrationEvent

	alias                string
	description          string
	internalSystemPrompt string
	externalSystemPrompt string
	visibility           string
	version              uint32
}

func NewAgentUpdated(
	aggregateID string,
	occurTime time.Time,
	alias string,
	description string,
	internalSystemPrompt string,
	externalSystemPrompt string,
	visibility string,
	version uint32,
) AgentUpdated {
	return AgentUpdated{
		BaseIntegrationEvent: NewBaseIntegrationEvent(aggregateID, occurTime),

		alias:                alias,
		description:          description,
		internalSystemPrompt: internalSystemPrompt,
		externalSystemPrompt: externalSystemPrompt,
		visibility:           visibility,
		version:              version,
	}
}

func (e AgentUpdated) Type() string {
	return "ai.agent.updated"
}

func (e AgentUpdated) AggregateType() string {
	return "agent"
}

func (e AgentUpdated) Alias() string {
	return e.alias
}

func (e AgentUpdated) Description() string {
	return e.description
}

func (e AgentUpdated) InternalSystemPrompt() string {
	return e.internalSystemPrompt
}

func (e AgentUpdated) ExternalSystemPrompt() string {
	return e.externalSystemPrompt
}

func (e AgentUpdated) Visibility() string {
	return e.visibility
}

func (e AgentUpdated) Version() uint32 {
	return e.version
}
