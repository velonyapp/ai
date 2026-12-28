package domainevent

import (
	"context"

	"github.com/velonyapp/ai/internal/domain/event"
)

type Handler[T event.DomainEvent] interface {
	Execute(ctx context.Context, event T) error
}
