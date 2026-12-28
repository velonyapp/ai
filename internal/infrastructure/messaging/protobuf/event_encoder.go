package protobuf

import (
	"fmt"

	"github.com/velonyapp/ai/internal/application/integrationevent"

	"google.golang.org/protobuf/proto"
)

type EventEncoder struct{}

func NewEventEncoder() *EventEncoder {
	return &EventEncoder{}
}

func (e *EventEncoder) Encode(eventPayload integrationevent.IntegrationEvent) (proto.Message, error) {
	switch eventPayload := eventPayload.(type) {
	case integrationevent.ModelCreated:
		return modelCreatedPayload(eventPayload), nil
	case integrationevent.ModelUpdated:
		return modelUpdatedPayload(eventPayload), nil
	case integrationevent.ModelDeleted:
		return modelDeletedPayload(eventPayload), nil
	case integrationevent.AgentCreated:
		return agentCreatedPayload(eventPayload), nil
	case integrationevent.AgentUpdated:
		return agentUpdatedPayload(eventPayload), nil
	case integrationevent.AgentDeleted:
		return agentDeletedPayload(eventPayload), nil
	case integrationevent.UserModelAdded:
		return userModelAddedPayload(eventPayload), nil
	case integrationevent.UserModelRemoved:
		return userModelRemovedPayload(eventPayload), nil
	case integrationevent.UserAgentAdded:
		return userAgentAddedPayload(eventPayload), nil
	case integrationevent.UserAgentRemoved:
		return userAgentRemovedPayload(eventPayload), nil
	default:
		return nil, fmt.Errorf("unknown integration event %T", eventPayload)
	}
}
