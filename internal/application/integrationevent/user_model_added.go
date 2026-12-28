package integrationevent

import "time"

var _ IntegrationEvent = (*UserModelAdded)(nil)

type UserModelAdded struct {
	BaseIntegrationEvent

	userID  string
	modelID string
	version uint32
}

func NewUserModelAdded(
	aggregateID string,
	occurTime time.Time,
	userID string,
	modelID string,
	version uint32,
) UserModelAdded {
	return UserModelAdded{
		BaseIntegrationEvent: NewBaseIntegrationEvent(aggregateID, occurTime),

		userID:  userID,
		modelID: modelID,
		version: version,
	}
}

func (e UserModelAdded) Type() string {
	return "ai.user-model.added"
}

func (e UserModelAdded) AggregateType() string {
	return "user-model"
}

func (e UserModelAdded) UserID() string {
	return e.userID
}

func (e UserModelAdded) ModelID() string {
	return e.modelID
}

func (e UserModelAdded) Version() uint32 {
	return e.version
}
