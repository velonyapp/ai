package integrationevent

import "time"

var _ IntegrationEvent = (*UserAgentRemoved)(nil)

type UserAgentRemoved struct {
	BaseIntegrationEvent

	userID  string
	agentID string
}

func NewUserAgentRemoved(
	aggregateID string,
	occurTime time.Time,
	userID string,
	agentID string,
) UserAgentRemoved {
	return UserAgentRemoved{
		BaseIntegrationEvent: NewBaseIntegrationEvent(aggregateID, occurTime),

		userID:  userID,
		agentID: agentID,
	}
}

func (e UserAgentRemoved) Type() string {
	return "ai.user-agent.removed"
}

func (e UserAgentRemoved) AggregateType() string {
	return "user-agent"
}

func (e UserAgentRemoved) UserID() string {
	return e.userID
}

func (e UserAgentRemoved) AgentID() string {
	return e.agentID
}
