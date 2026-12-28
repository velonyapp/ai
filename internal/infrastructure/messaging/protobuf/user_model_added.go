package protobuf

import (
	v1 "github.com/velonyapp/ai/gen/event/v1"
	"github.com/velonyapp/ai/internal/application/integrationevent"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func userModelAddedPayload(event integrationevent.UserModelAdded) *v1.UserModelAddedPayload {
	return &v1.UserModelAddedPayload{
		UserModelId: event.AggregateID(),
		UserId:      event.UserID(),
		ModelId:     event.ModelID(),
		AddTime:     timestamppb.New(event.OccurTime()),
		Version:     event.Version(),
	}
}
