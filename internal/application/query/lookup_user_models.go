package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type LookupUserModels struct {
	UserID       string
	UserModelIDs []string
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
	userID := vo.NewUserID(qry.UserID)

	userModelIDs := make([]vo.UserModelID, len(qry.UserModelIDs))
	for i, userModelID := range qry.UserModelIDs {
		userModelIDs[i], _ = vo.NewUserModelID(userModelID)
	}

	userModels, err := h.userModelQuery.BatchFind(ctx, userID, userModelIDs)
	if err != nil {
		return LookupUserModelsResult{}, err
	}

	userModelResults := make(map[string]common.UserModelResult, len(userModels))
	for i, userModelID := range userModelIDs {
		userModel, ok := userModels[userModelID]
		if !ok {
			continue
		}

		userModelResults[qry.UserModelIDs[i]] = userModel
	}

	return LookupUserModelsResult{
		UserModels: userModelResults,
	}, nil
}
