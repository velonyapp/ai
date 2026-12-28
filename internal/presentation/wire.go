package presentation

import (
	"github.com/velonyapp/ai/internal/presentation/middleware"
	"github.com/velonyapp/ai/internal/presentation/service"
	"github.com/velonyapp/ai/internal/presentation/transport"

	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	service.NewAPI,
	service.NewConsumer,
	transport.NewGRPCServer,
	transport.NewHTTPServer,
	transport.NewKafkaConsumer,
	middleware.NewTracing,
	middleware.NewMetrics,
	middleware.NewErrorMapper,
	middleware.NewAuthentication,
	middleware.NewValidation,
)
