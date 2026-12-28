//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package main

import (
	"log/slog"

	"github.com/velonyapp/ai/internal/application"
	"github.com/velonyapp/ai/internal/conf"
	"github.com/velonyapp/ai/internal/domain"
	"github.com/velonyapp/ai/internal/infrastructure"
	"github.com/velonyapp/ai/internal/presentation"

	"github.com/go-kratos/kratos/v3"
	"github.com/google/wire"
)

// wireApp init kratos application.
func wireApp(
	*conf.Auth,
	*conf.Crypto,
	*conf.Transport,
	*conf.Data,
	*slog.Logger,
) (*kratos.App, func(), error) {
	panic(wire.Build(
		domain.ProviderSet,
		application.ProviderSet,
		infrastructure.ProviderSet,
		presentation.ProviderSet,
		newApp,
	))
}
