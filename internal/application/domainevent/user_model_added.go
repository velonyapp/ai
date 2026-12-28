package domainevent

import (
	"context"

	"github.com/velonyapp/ai/internal/application/integrationevent"
	"github.com/velonyapp/ai/internal/application/port"
	"github.com/velonyapp/ai/internal/domain/event"
)

var _ Handler[event.UserModelAdded] = (*UserModelAddedHandler)(nil)

type UserModelAddedHandler struct {
	eventPublisher port.EventPublisher
}

func NewUserModelAddedHandler(
	eventPublisher port.EventPublisher,
) *UserModelAddedHandler {
	return &UserModelAddedHandler{
		eventPublisher: eventPublisher,
	}
}

func (h *UserModelAddedHandler) Execute(ctx context.Context, domainEvent event.UserModelAdded) error {
	integrationEvent := integrationevent.NewUserModelAdded(
		domainEvent.AggregateID(),
		domainEvent.AddTime(),
		domainEvent.UserID().String(),
		domainEvent.ModelID().String(),
		domainEvent.Version(),
	)

	return h.eventPublisher.Publish(ctx, integrationEvent)
}
