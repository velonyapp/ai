package domainevent

import (
	"context"

	"github.com/velonyapp/ai/internal/application/integrationevent"
	"github.com/velonyapp/ai/internal/application/port"
	"github.com/velonyapp/ai/internal/domain/event"
)

var _ Handler[event.AgentDeleted] = (*AgentDeletedHandler)(nil)

type AgentDeletedHandler struct {
	eventPublisher port.EventPublisher
}

func NewAgentDeletedHandler(
	eventPublisher port.EventPublisher,
) *AgentDeletedHandler {
	return &AgentDeletedHandler{
		eventPublisher: eventPublisher,
	}
}

func (h *AgentDeletedHandler) Execute(ctx context.Context, domainEvent event.AgentDeleted) error {
	integrationEvent := integrationevent.NewAgentDeleted(
		domainEvent.AggregateID(),
		domainEvent.DeleteTime(),
	)

	return h.eventPublisher.Publish(ctx, integrationEvent)
}
