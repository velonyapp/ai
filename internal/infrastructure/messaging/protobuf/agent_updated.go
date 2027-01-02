package protobuf

import (
	v1 "github.com/velonyapp/ai/gen/event/v1"
	"github.com/velonyapp/ai/internal/application/integrationevent"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func agentUpdatedPayload(event integrationevent.AgentUpdated) *v1.AgentUpdatedPayload {
	return &v1.AgentUpdatedPayload{
		AgentId:              event.AggregateID(),
		Alias:                event.Alias(),
		Description:          event.Description(),
		InternalSystemPrompt: event.InternalSystemPrompt(),
		ExternalSystemPrompt: event.ExternalSystemPrompt(),
		Visibility:           event.Visibility(),
		UpdateTime:           timestamppb.New(event.OccurTime()),
		Version:              event.Version(),
	}
}
