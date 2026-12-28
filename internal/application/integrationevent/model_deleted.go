package integrationevent

import "time"

var _ IntegrationEvent = (*ModelDeleted)(nil)

type ModelDeleted struct {
	BaseIntegrationEvent
}

func NewModelDeleted(
	aggregateID string,
	occurTime time.Time,
) ModelDeleted {
	return ModelDeleted{
		BaseIntegrationEvent: NewBaseIntegrationEvent(aggregateID, occurTime),
	}
}

func (e ModelDeleted) Type() string {
	return "ai.model.deleted"
}

func (e ModelDeleted) AggregateType() string {
	return "model"
}
