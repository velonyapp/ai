package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type BatchGetUserModels struct {
	ActorID      string
	UserID       string
	UserModelIDs []string
}

type BatchGetUserModelsResult struct {
	UserModels []common.UserModelResult
}

func (BatchGetUserModels) resultType() BatchGetUserModelsResult {
	return BatchGetUserModelsResult{}
}

type BatchGetUserModelsHandler Handler[BatchGetUserModels, BatchGetUserModelsResult]

type batchGetUserModelsHandler struct {
	userModelQuery UserModel
}

func NewBatchGetUserModelsHandler(
	userModelQuery UserModel,
) BatchGetUserModelsHandler {
	return &batchGetUserModelsHandler{
		userModelQuery: userModelQuery,
	}
}

func (h *batchGetUserModelsHandler) Handle(
	ctx context.Context,
	qry BatchGetUserModels,
) (BatchGetUserModelsResult, error) {
	actorID := vo.NewUserID(qry.ActorID)
	userID := vo.NewUserID(qry.UserID)

	userModelIDs := make([]vo.UserModelID, len(qry.UserModelIDs))
	for i, userModelID := range qry.UserModelIDs {
		userModelIDs[i], _ = vo.NewUserModelID(userModelID)
	}

	userModels, err := h.userModelQuery.BatchFind(ctx, userID, userModelIDs, UserModelScope{
		UserID: actorID,
	})
	if err != nil {
		return BatchGetUserModelsResult{}, err
	}

	userModelResults := make([]common.UserModelResult, len(userModelIDs))
	for i, userModelID := range userModelIDs {
		userModel, ok := userModels[userModelID]
		if !ok {
			return BatchGetUserModelsResult{}, common.ErrUserModelNotFound
		}

		userModelResults[i] = userModel
	}

	return BatchGetUserModelsResult{
		UserModels: userModelResults,
	}, nil
}
