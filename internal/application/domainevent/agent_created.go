package domainevent

import (
	"context"

	"github.com/velonyapp/ai/internal/application/integrationevent"
	"github.com/velonyapp/ai/internal/application/port"
	"github.com/velonyapp/ai/internal/domain/event"
)

var _ Handler[event.AgentCreated] = (*AgentCreatedHandler)(nil)

type AgentCreatedHandler struct {
	eventPublisher port.EventPublisher
}

func NewAgentCreatedHandler(
	eventPublisher port.EventPublisher,
) *AgentCreatedHandler {
	return &AgentCreatedHandler{
		eventPublisher: eventPublisher,
	}
}

func (h *AgentCreatedHandler) Execute(ctx context.Context, domainEvent event.AgentCreated) error {
	integrationEvent := integrationevent.NewAgentCreated(
		domainEvent.AggregateID(),
		domainEvent.CreateTime(),
		domainEvent.UserID().String(),
		domainEvent.Alias().String(),
		domainEvent.Description().String(),
		domainEvent.InternalSystemPrompt().String(),
		domainEvent.ExternalSystemPrompt().String(),
		domainEvent.Visibility().String(),
		domainEvent.Version(),
	)

	return h.eventPublisher.Publish(ctx, integrationEvent)
}
