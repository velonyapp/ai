package domainevent

import (
	"context"

	"github.com/velonyapp/ai/internal/application/integrationevent"
	"github.com/velonyapp/ai/internal/application/port"
	"github.com/velonyapp/ai/internal/domain/event"
)

var _ Handler[event.UserAgentRemoved] = (*UserAgentRemovedHandler)(nil)

type UserAgentRemovedHandler struct {
	eventPublisher port.EventPublisher
}

func NewUserAgentRemovedHandler(
	eventPublisher port.EventPublisher,
) *UserAgentRemovedHandler {
	return &UserAgentRemovedHandler{
		eventPublisher: eventPublisher,
	}
}

func (h *UserAgentRemovedHandler) Execute(ctx context.Context, domainEvent event.UserAgentRemoved) error {
	integrationEvent := integrationevent.NewUserAgentRemoved(
		domainEvent.AggregateID(),
		domainEvent.RemoveTime(),
		domainEvent.UserID().String(),
		domainEvent.AgentID().String(),
	)

	return h.eventPublisher.Publish(ctx, integrationEvent)
}
