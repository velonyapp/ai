package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type LookupUserModels struct {
	ActorID  string
	UserID   string
	ModelIDs []string
}

type LookupUserModelsResult struct {
	UserModels map[string]common.UserModelResult
}

func (LookupUserModels) resultType() LookupUserModelsResult {
	return LookupUserModelsResult{}
}

type LookupUserModelsHandler Handler[LookupUserModels, LookupUserModelsResult]

type lookupUserModelsHandler struct {
	userModelQuery UserModel
}

func NewLookupUserModelsHandler(
	userModelQuery UserModel,
) LookupUserModelsHandler {
	return &lookupUserModelsHandler{
		userModelQuery: userModelQuery,
	}
}

func (h *lookupUserModelsHandler) Handle(
	ctx context.Context,
	qry LookupUserModels,
) (LookupUserModelsResult, error) {
	actorID := vo.NewUserID(qry.ActorID)
	userID := vo.NewUserID(qry.UserID)

	modelIDs := make([]vo.ModelID, len(qry.ModelIDs))
	for i, modelID := range qry.ModelIDs {
		modelIDs[i], _ = vo.NewModelID(modelID)
	}

	userModels, err := h.userModelQuery.BatchFindByModelIDs(ctx, userID, modelIDs, UserModelScope{
		UserID: actorID,
	})
	if err != nil {
		return LookupUserModelsResult{}, err
	}

	userModelResults := make(map[string]common.UserModelResult, len(userModels))
	for i, modelID := range modelIDs {
		userModel, ok := userModels[modelID]
		if !ok {
			continue
		}

		userModelResults[qry.ModelIDs[i]] = userModel
	}

	return LookupUserModelsResult{
		UserModels: userModelResults,
	}, nil
}
