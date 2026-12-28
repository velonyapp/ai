package event

import (
	"time"

	"github.com/velonyapp/ai/internal/domain/vo"
)

var _ DomainEvent = (*UserAgentRemoved)(nil)

type UserAgentRemoved struct {
	BaseDomainEvent

	userID     vo.UserID
	agentID    vo.AgentID
	removeTime time.Time
}

func NewUserAgentRemoved(
	userAgentID vo.UserAgentID,
	userID vo.UserID,
	agentID vo.AgentID,
	removeTime time.Time,
) UserAgentRemoved {
	return UserAgentRemoved{
		BaseDomainEvent: NewBaseDomainEvent(userAgentID.String()),

		userID:     userID,
		agentID:    agentID,
		removeTime: removeTime,
	}
}

func (e UserAgentRemoved) UserID() vo.UserID {
	return e.userID
}

func (e UserAgentRemoved) AgentID() vo.AgentID {
	return e.agentID
}

func (e UserAgentRemoved) RemoveTime() time.Time {
	return e.removeTime
}
