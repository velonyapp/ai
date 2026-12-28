package event

import (
	"time"

	"github.com/velonyapp/ai/internal/domain/vo"
)

var _ DomainEvent = (*AgentDeleted)(nil)

type AgentDeleted struct {
	BaseDomainEvent

	deleteTime time.Time
}

func NewAgentDeleted(
	agentID vo.AgentID,
	deleteTime time.Time,
	version uint32,
) AgentDeleted {
	return AgentDeleted{
		BaseDomainEvent: NewBaseDomainEvent(agentID.String()),
		deleteTime:      deleteTime,
	}
}

func (e AgentDeleted) DeleteTime() time.Time {
	return e.deleteTime
}
