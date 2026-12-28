package integrationevent

import "time"

var _ IntegrationEvent = (*UserAgentAdded)(nil)

type UserAgentAdded struct {
	BaseIntegrationEvent

	userID  string
	agentID string
	version uint32
}

func NewUserAgentAdded(
	aggregateID string,
	occurTime time.Time,
	userID string,
	agentID string,
	version uint32,
) UserAgentAdded {
	return UserAgentAdded{
		BaseIntegrationEvent: NewBaseIntegrationEvent(aggregateID, occurTime),

		userID:  userID,
		agentID: agentID,
		version: version,
	}
}

func (e UserAgentAdded) Type() string {
	return "ai.user-agent.added"
}

func (e UserAgentAdded) AggregateType() string {
	return "user-agent"
}

func (e UserAgentAdded) UserID() string {
	return e.userID
}

func (e UserAgentAdded) AgentID() string {
	return e.agentID
}

func (e UserAgentAdded) Version() uint32 {
	return e.version
}
