package protobuf

import (
	v1 "github.com/velonyapp/ai/gen/event/v1"
	"github.com/velonyapp/ai/internal/application/integrationevent"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func userAgentRemovedPayload(event integrationevent.UserAgentRemoved) *v1.UserAgentRemovedPayload {
	return &v1.UserAgentRemovedPayload{
		UserAgentId: event.AggregateID(),
		UserId:      event.UserID(),
		AgentId:     event.AgentID(),
		RemoveTime:  timestamppb.New(event.OccurTime()),
	}
}
