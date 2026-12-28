package domainevent

import (
	"context"

	"github.com/velonyapp/ai/internal/application/integrationevent"
	"github.com/velonyapp/ai/internal/application/port"
	"github.com/velonyapp/ai/internal/domain/event"
)

var _ Handler[event.UserAgentAdded] = (*UserAgentAddedHandler)(nil)

type UserAgentAddedHandler struct {
	eventPublisher port.EventPublisher
}

func NewUserAgentAddedHandler(
	eventPublisher port.EventPublisher,
) *UserAgentAddedHandler {
	return &UserAgentAddedHandler{
		eventPublisher: eventPublisher,
	}
}

func (h *UserAgentAddedHandler) Execute(ctx context.Context, domainEvent event.UserAgentAdded) error {
	integrationEvent := integrationevent.NewUserAgentAdded(
		domainEvent.AggregateID(),
		domainEvent.AddTime(),
		domainEvent.UserID().String(),
		domainEvent.AgentID().String(),
		domainEvent.Version(),
	)

	return h.eventPublisher.Publish(ctx, integrationEvent)
}
