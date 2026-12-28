package infrastructure

import (
	"github.com/velonyapp/ai/internal/infrastructure/crypto"
	"github.com/velonyapp/ai/internal/infrastructure/data/mysql"
	"github.com/velonyapp/ai/internal/infrastructure/messaging/protobuf"

	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	crypto.NewAPIKeyCipher,
	mysql.NewConnection,
	mysql.NewUnitOfWork,
	mysql.NewModelRepo,
	mysql.NewAgentRepo,
	mysql.NewUserModelRepo,
	mysql.NewUserAgentRepo,
	mysql.NewUserRepo,
	mysql.NewModelQuery,
	mysql.NewAgentQuery,
	mysql.NewUserModelQuery,
	mysql.NewUserAgentQuery,
	mysql.NewUserQuery,
	mysql.NewEventPublisher,
	protobuf.NewEventEncoder,
)
