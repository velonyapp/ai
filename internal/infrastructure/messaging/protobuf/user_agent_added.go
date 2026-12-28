package protobuf

import (
	v1 "github.com/velonyapp/ai/gen/event/v1"
	"github.com/velonyapp/ai/internal/application/integrationevent"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func userAgentAddedPayload(event integrationevent.UserAgentAdded) *v1.UserAgentAddedPayload {
	return &v1.UserAgentAddedPayload{
		UserAgentId: event.AggregateID(),
		UserId:      event.UserID(),
		AgentId:     event.AgentID(),
		AddTime:     timestamppb.New(event.OccurTime()),
		Version:     event.Version(),
	}
}
