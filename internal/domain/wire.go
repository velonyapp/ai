package domain

import (
	"github.com/velonyapp/ai/internal/domain/service"

	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	service.NewModelPolicy,
	service.NewAgentPolicy,
	service.NewUserModelPolicy,
	service.NewUserAgentPolicy,
)
