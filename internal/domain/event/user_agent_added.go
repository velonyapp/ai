package event

import (
	"time"

	"github.com/velonyapp/ai/internal/domain/vo"
)

var _ DomainEvent = (*UserAgentAdded)(nil)

type UserAgentAdded struct {
	BaseDomainEvent

	userID  vo.UserID
	agentID vo.AgentID
	addTime time.Time
	version uint32
}

func NewUserAgentAdded(
	userAgentID vo.UserAgentID,
	userID vo.UserID,
	agentID vo.AgentID,
	addTime time.Time,
	version uint32,
) UserAgentAdded {
	return UserAgentAdded{
		BaseDomainEvent: NewBaseDomainEvent(userAgentID.String()),

		userID:  userID,
		agentID: agentID,
		addTime: addTime,
		version: version,
	}
}

func (e UserAgentAdded) UserID() vo.UserID {
	return e.userID
}

func (e UserAgentAdded) AgentID() vo.AgentID {
	return e.agentID
}

func (e UserAgentAdded) AddTime() time.Time {
	return e.addTime
}

func (e UserAgentAdded) Version() uint32 {
	return e.version
}
