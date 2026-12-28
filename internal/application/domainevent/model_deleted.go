package domainevent

import (
	"context"

	"github.com/velonyapp/ai/internal/application/integrationevent"
	"github.com/velonyapp/ai/internal/application/port"
	"github.com/velonyapp/ai/internal/domain/event"
)

var _ Handler[event.ModelDeleted] = (*ModelDeletedHandler)(nil)

type ModelDeletedHandler struct {
	eventPublisher port.EventPublisher
}

func NewModelDeletedHandler(
	eventPublisher port.EventPublisher,
) *ModelDeletedHandler {
	return &ModelDeletedHandler{
		eventPublisher: eventPublisher,
	}
}

func (h *ModelDeletedHandler) Execute(ctx context.Context, domainEvent event.ModelDeleted) error {
	integrationEvent := integrationevent.NewModelDeleted(
		domainEvent.AggregateID(),
		domainEvent.DeleteTime(),
	)

	return h.eventPublisher.Publish(ctx, integrationEvent)
}
