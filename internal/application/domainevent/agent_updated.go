package domainevent

import (
	"context"

	"github.com/velonyapp/ai/internal/application/integrationevent"
	"github.com/velonyapp/ai/internal/application/port"
	"github.com/velonyapp/ai/internal/domain/event"
)

var _ Handler[event.AgentUpdated] = (*AgentUpdatedHandler)(nil)

type AgentUpdatedHandler struct {
	eventPublisher port.EventPublisher
}

func NewAgentUpdatedHandler(
	eventPublisher port.EventPublisher,
) *AgentUpdatedHandler {
	return &AgentUpdatedHandler{
		eventPublisher: eventPublisher,
	}
}

func (h *AgentUpdatedHandler) Execute(ctx context.Context, domainEvent event.AgentUpdated) error {
	integrationEvent := integrationevent.NewAgentUpdated(
		domainEvent.AggregateID(),
		domainEvent.UpdateTime(),
		domainEvent.Alias().String(),
		domainEvent.Description().String(),
		domainEvent.InternalSystemPrompt().String(),
		domainEvent.ExternalSystemPrompt().String(),
		domainEvent.Visibility().String(),
		domainEvent.Version(),
	)

	return h.eventPublisher.Publish(ctx, integrationEvent)
}
