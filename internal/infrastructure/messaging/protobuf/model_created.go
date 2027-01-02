package protobuf

import (
	v1 "github.com/velonyapp/ai/gen/event/v1"
	"github.com/velonyapp/ai/internal/application/integrationevent"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func modelCreatedPayload(event integrationevent.ModelCreated) *v1.ModelCreatedPayload {
	return &v1.ModelCreatedPayload{
		ModelId:     event.AggregateID(),
		UserId:      event.UserID(),
		DisplayName: event.DisplayName(),
		Description: event.Description(),
		Provider:    event.Provider(),
		BaseUrl:     event.BaseURL(),
		BaseModel:   event.BaseModel(),
		ApiKeySet:   event.APIKeySet(),
		Visibility:  event.Visibility(),
		CreateTime:  timestamppb.New(event.OccurTime()),
		Version:     event.Version(),
	}
}
