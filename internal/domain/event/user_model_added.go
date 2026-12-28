package event

import (
	"time"

	"github.com/velonyapp/ai/internal/domain/vo"
)

var _ DomainEvent = (*UserModelAdded)(nil)

type UserModelAdded struct {
	BaseDomainEvent

	userID  vo.UserID
	modelID vo.ModelID
	addTime time.Time
	version uint32
}

func NewUserModelAdded(
	userModelID vo.UserModelID,
	userID vo.UserID,
	modelID vo.ModelID,
	addTime time.Time,
	version uint32,
) UserModelAdded {
	return UserModelAdded{
		BaseDomainEvent: NewBaseDomainEvent(userModelID.String()),

		userID:  userID,
		modelID: modelID,
		addTime: addTime,
		version: version,
	}
}

func (e UserModelAdded) UserID() vo.UserID {
	return e.userID
}

func (e UserModelAdded) ModelID() vo.ModelID {
	return e.modelID
}

func (e UserModelAdded) AddTime() time.Time {
	return e.addTime
}

func (e UserModelAdded) Version() uint32 {
	return e.version
}
