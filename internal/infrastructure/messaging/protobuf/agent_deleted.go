package protobuf

import (
	v1 "github.com/velonyapp/ai/gen/event/v1"
	"github.com/velonyapp/ai/internal/application/integrationevent"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func agentDeletedPayload(event integrationevent.AgentDeleted) *v1.AgentDeletedPayload {
	return &v1.AgentDeletedPayload{
		AgentId:    event.AggregateID(),
		DeleteTime: timestamppb.New(event.OccurTime()),
	}
}
