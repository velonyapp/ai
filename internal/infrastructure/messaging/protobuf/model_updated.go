package protobuf

import (
	v1 "github.com/velonyapp/ai/gen/event/v1"
	"github.com/velonyapp/ai/internal/application/integrationevent"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func modelUpdatedPayload(event integrationevent.ModelUpdated) *v1.ModelUpdatedPayload {
	return &v1.ModelUpdatedPayload{
		ModelId:     event.AggregateID(),
		DisplayName: event.DisplayName(),
		Description: event.Description(),
		Provider:    event.Provider(),
		BaseUrl:     event.BaseURL(),
		BaseModel:   event.BaseModel(),
		ApiKeySet:   event.APIKeySet(),
		Visibility:  event.Visibility(),
		UpdateTime:  timestamppb.New(event.OccurTime()),
		Version:     event.Version(),
	}
}
