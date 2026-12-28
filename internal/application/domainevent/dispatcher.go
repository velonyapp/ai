package domainevent

import (
	"context"
	"fmt"
	"reflect"

	"github.com/velonyapp/ai/internal/domain/event"
)

type Dispatcher struct {
	handlers map[reflect.Type][]func(
		context.Context,
		event.DomainEvent,
	) error
}

func NewDispatcher(
	modelCreatedHandler *ModelCreatedHandler,
	modelUpdatedHandler *ModelUpdatedHandler,
	modelDeletedHandler *ModelDeletedHandler,
	agentCreatedHandler *AgentCreatedHandler,
	agentUpdatedHandler *AgentUpdatedHandler,
	agentDeletedHandler *AgentDeletedHandler,
	userModelAddedHandler *UserModelAddedHandler,
	userModelRemovedHandler *UserModelRemovedHandler,
	userAgentAddedHandler *UserAgentAddedHandler,
	userAgentRemovedHandler *UserAgentRemovedHandler,
) *Dispatcher {
	dispatcher := &Dispatcher{
		handlers: make(
			map[reflect.Type][]func(
				context.Context,
				event.DomainEvent,
			) error,
		),
	}

	registerHandler(dispatcher, modelCreatedHandler)
	registerHandler(dispatcher, modelUpdatedHandler)
	registerHandler(dispatcher, modelDeletedHandler)
	registerHandler(dispatcher, agentCreatedHandler)
	registerHandler(dispatcher, agentUpdatedHandler)
	registerHandler(dispatcher, agentDeletedHandler)
	registerHandler(dispatcher, userModelAddedHandler)
	registerHandler(dispatcher, userModelRemovedHandler)
	registerHandler(dispatcher, userAgentAddedHandler)
	registerHandler(dispatcher, userAgentRemovedHandler)

	return dispatcher
}

func (d *Dispatcher) Dispatch(ctx context.Context, event event.DomainEvent) error {
	handlers := d.handlers[reflect.TypeOf(event)]

	for _, handler := range handlers {
		if err := handler(ctx, event); err != nil {
			return err
		}
	}

	return nil
}

func registerHandler[T event.DomainEvent](d *Dispatcher, h Handler[T]) {
	eventType := reflect.TypeOf((*T)(nil)).Elem()

	d.handlers[eventType] = append(
		d.handlers[eventType],
		func(ctx context.Context, event event.DomainEvent) error {
			typedEvent, ok := event.(T)
			if !ok {
				return fmt.Errorf(
					"invalid domain event type: expected %v, got %T",
					eventType,
					event,
				)
			}

			return h.Execute(ctx, typedEvent)
		},
	)
}
