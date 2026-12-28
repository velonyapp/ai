package domainevent

import (
	"context"

	"github.com/velonyapp/ai/internal/application/integrationevent"
	"github.com/velonyapp/ai/internal/application/port"
	"github.com/velonyapp/ai/internal/domain/event"
)

var _ Handler[event.UserModelRemoved] = (*UserModelRemovedHandler)(nil)

type UserModelRemovedHandler struct {
	eventPublisher port.EventPublisher
}

func NewUserModelRemovedHandler(
	eventPublisher port.EventPublisher,
) *UserModelRemovedHandler {
	return &UserModelRemovedHandler{
		eventPublisher: eventPublisher,
	}
}

func (h *UserModelRemovedHandler) Execute(ctx context.Context, domainEvent event.UserModelRemoved) error {
	integrationEvent := integrationevent.NewUserModelRemoved(
		domainEvent.AggregateID(),
		domainEvent.RemoveTime(),
		domainEvent.UserID().String(),
		domainEvent.ModelID().String(),
	)

	return h.eventPublisher.Publish(ctx, integrationEvent)
}
