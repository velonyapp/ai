package integrationevent

import "time"

var _ IntegrationEvent = (*UserModelRemoved)(nil)

type UserModelRemoved struct {
	BaseIntegrationEvent

	userID  string
	modelID string
}

func NewUserModelRemoved(
	aggregateID string,
	occurTime time.Time,
	userID string,
	modelID string,
) UserModelRemoved {
	return UserModelRemoved{
		BaseIntegrationEvent: NewBaseIntegrationEvent(aggregateID, occurTime),

		userID:  userID,
		modelID: modelID,
	}
}

func (e UserModelRemoved) Type() string {
	return "ai.user-model.removed"
}

func (e UserModelRemoved) AggregateType() string {
	return "user-model"
}

func (e UserModelRemoved) UserID() string {
	return e.userID
}

func (e UserModelRemoved) ModelID() string {
	return e.modelID
}
