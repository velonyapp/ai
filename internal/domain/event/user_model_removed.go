package event

import (
	"time"

	"github.com/velonyapp/ai/internal/domain/vo"
)

var _ DomainEvent = (*UserModelRemoved)(nil)

type UserModelRemoved struct {
	BaseDomainEvent

	userID     vo.UserID
	modelID    vo.ModelID
	removeTime time.Time
}

func NewUserModelRemoved(
	userModelID vo.UserModelID,
	userID vo.UserID,
	modelID vo.ModelID,
	removeTime time.Time,
) UserModelRemoved {
	return UserModelRemoved{
		BaseDomainEvent: NewBaseDomainEvent(userModelID.String()),

		userID:     userID,
		modelID:    modelID,
		removeTime: removeTime,
	}
}

func (e UserModelRemoved) UserID() vo.UserID {
	return e.userID
}

func (e UserModelRemoved) ModelID() vo.ModelID {
	return e.modelID
}

func (e UserModelRemoved) RemoveTime() time.Time {
	return e.removeTime
}
