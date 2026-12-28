package event

import (
	"time"

	"github.com/velonyapp/ai/internal/domain/vo"
)

var _ DomainEvent = (*ModelDeleted)(nil)

type ModelDeleted struct {
	BaseDomainEvent

	deleteTime time.Time
}

func NewModelDeleted(
	modelID vo.ModelID,
	deleteTime time.Time,
	version uint32,
) ModelDeleted {
	return ModelDeleted{
		BaseDomainEvent: NewBaseDomainEvent(modelID.String()),
		deleteTime:      deleteTime,
	}
}

func (e ModelDeleted) DeleteTime() time.Time {
	return e.deleteTime
}
