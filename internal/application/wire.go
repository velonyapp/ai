package application

import (
	"github.com/velonyapp/ai/internal/application/command"
	"github.com/velonyapp/ai/internal/application/domainevent"
	"github.com/velonyapp/ai/internal/application/query"

	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	command.NewBus,
	command.NewCreateModelHandler,
	command.NewUpdateModelHandler,
	command.NewDeleteModelHandler,
	command.NewCreateAgentHandler,
	command.NewUpdateAgentHandler,
	command.NewDeleteAgentHandler,
	command.NewAddUserModelHandler,
	command.NewRemoveUserModelHandler,
	command.NewAddUserAgentHandler,
	command.NewRemoveUserAgentHandler,
	command.NewCreateUserHandler,
	command.NewDeleteUserHandler,
	query.NewBus,
	query.NewGetModelHandler,
	query.NewBatchGetModelsHandler,
	query.NewLookupModelsHandler,
	query.NewGetAgentHandler,
	query.NewBatchGetAgentsHandler,
	query.NewLookupAgentsHandler,
	query.NewGetUserModelHandler,
	query.NewListUserModelsHandler,
	query.NewBatchGetUserModelsHandler,
	query.NewLookupUserModelsHandler,
	query.NewGetUserAgentHandler,
	query.NewListUserAgentsHandler,
	query.NewBatchGetUserAgentsHandler,
	query.NewLookupUserAgentsHandler,
	domainevent.NewDispatcher,
	domainevent.NewModelCreatedHandler,
	domainevent.NewModelUpdatedHandler,
	domainevent.NewModelDeletedHandler,
	domainevent.NewAgentCreatedHandler,
	domainevent.NewAgentUpdatedHandler,
	domainevent.NewAgentDeletedHandler,
	domainevent.NewUserModelAddedHandler,
	domainevent.NewUserModelRemovedHandler,
	domainevent.NewUserAgentAddedHandler,
	domainevent.NewUserAgentRemovedHandler,
)
