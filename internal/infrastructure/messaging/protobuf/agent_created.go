package protobuf

import (
	v1 "github.com/velonyapp/ai/gen/event/v1"
	"github.com/velonyapp/ai/internal/application/integrationevent"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func agentCreatedPayload(event integrationevent.AgentCreated) *v1.AgentCreatedPayload {
	return &v1.AgentCreatedPayload{
		AgentId:              event.AggregateID(),
		UserId:               event.UserID(),
		Alias:                event.Alias(),
		Description:          event.Description(),
		InternalSystemPrompt: event.InternalSystemPrompt(),
		ExternalSystemPrompt: event.ExternalSystemPrompt(),
		Visibility:           event.Visibility(),
		CreateTime:           timestamppb.New(event.OccurTime()),
		Version:              event.Version(),
	}
}
