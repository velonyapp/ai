package protobuf

import (
	v1 "github.com/velonyapp/ai/gen/event/v1"
	"github.com/velonyapp/ai/internal/application/integrationevent"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func modelDeletedPayload(event integrationevent.ModelDeleted) *v1.ModelDeletedPayload {
	return &v1.ModelDeletedPayload{
		ModelId:    event.AggregateID(),
		DeleteTime: timestamppb.New(event.OccurTime()),
	}
}
