package protobuf

import (
	v1 "github.com/velonyapp/ai/gen/event/v1"
	"github.com/velonyapp/ai/internal/application/integrationevent"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func userModelRemovedPayload(event integrationevent.UserModelRemoved) *v1.UserModelRemovedPayload {
	return &v1.UserModelRemovedPayload{
		UserModelId: event.AggregateID(),
		UserId:      event.UserID(),
		ModelId:     event.ModelID(),
		RemoveTime:  timestamppb.New(event.OccurTime()),
	}
}
