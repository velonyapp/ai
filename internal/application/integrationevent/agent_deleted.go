package integrationevent

import "time"

var _ IntegrationEvent = (*AgentDeleted)(nil)

type AgentDeleted struct {
	BaseIntegrationEvent
}

func NewAgentDeleted(
	aggregateID string,
	occurTime time.Time,
) AgentDeleted {
	return AgentDeleted{
		BaseIntegrationEvent: NewBaseIntegrationEvent(aggregateID, occurTime),
	}
}

func (e AgentDeleted) Type() string {
	return "ai.agent.deleted"
}

func (e AgentDeleted) AggregateType() string {
	return "agent"
}
