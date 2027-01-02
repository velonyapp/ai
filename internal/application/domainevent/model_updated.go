package domainevent

import (
	"context"

	"github.com/velonyapp/ai/internal/application/integrationevent"
	"github.com/velonyapp/ai/internal/application/port"
	"github.com/velonyapp/ai/internal/domain/event"
)

var _ Handler[event.ModelUpdated] = (*ModelUpdatedHandler)(nil)

type ModelUpdatedHandler struct {
	eventPublisher port.EventPublisher
}

func NewModelUpdatedHandler(
	eventPublisher port.EventPublisher,
) *ModelUpdatedHandler {
	return &ModelUpdatedHandler{
		eventPublisher: eventPublisher,
	}
}

func (h *ModelUpdatedHandler) Execute(ctx context.Context, domainEvent event.ModelUpdated) error {
	integrationEvent := integrationevent.NewModelUpdated(
		domainEvent.AggregateID(),
		domainEvent.UpdateTime(),
		domainEvent.DisplayName().String(),
		domainEvent.Description().String(),
		domainEvent.Provider().String(),
		domainEvent.BaseURL().String(),
		domainEvent.BaseModel().String(),
		domainEvent.APIKeySet(),
		domainEvent.Visibility().String(),
		domainEvent.Version(),
	)

	return h.eventPublisher.Publish(ctx, integrationEvent)
}
