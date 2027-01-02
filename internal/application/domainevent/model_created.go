package domainevent

import (
	"context"

	"github.com/velonyapp/ai/internal/application/integrationevent"
	"github.com/velonyapp/ai/internal/application/port"
	"github.com/velonyapp/ai/internal/domain/event"
)

var _ Handler[event.ModelCreated] = (*ModelCreatedHandler)(nil)

type ModelCreatedHandler struct {
	eventPublisher port.EventPublisher
}

func NewModelCreatedHandler(
	eventPublisher port.EventPublisher,
) *ModelCreatedHandler {
	return &ModelCreatedHandler{
		eventPublisher: eventPublisher,
	}
}

func (h *ModelCreatedHandler) Execute(ctx context.Context, domainEvent event.ModelCreated) error {
	integrationEvent := integrationevent.NewModelCreated(
		domainEvent.AggregateID(),
		domainEvent.CreateTime(),
		domainEvent.UserID().String(),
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
