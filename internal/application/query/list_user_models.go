package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type ListUserModels struct {
	ActorID string
	UserID  string

	PageSize  int32
	PageToken string
}

type ListUserModelsResult struct {
	UserModels    []common.UserModelResult
	NextPageToken string
}

func (ListUserModels) resultType() ListUserModelsResult {
	return ListUserModelsResult{}
}

type ListUserModelsHandler Handler[ListUserModels, ListUserModelsResult]

type listUserModelsHandler struct {
	userModelQuery UserModel
}

func NewListUserModelsHandler(
	userModelQuery UserModel,
) ListUserModelsHandler {
	return &listUserModelsHandler{
		userModelQuery: userModelQuery,
	}
}

func (h *listUserModelsHandler) Handle(
	ctx context.Context,
	qry ListUserModels,
) (ListUserModelsResult, error) {
	actorID := vo.NewUserID(qry.ActorID)
	userID := vo.NewUserID(qry.UserID)

	userModels, nextPageToken, err := h.userModelQuery.List(
		ctx,
		userID,
		UserModelScope{
			UserID: actorID,
		},
		qry.PageSize,
		qry.PageToken,
	)
	if err != nil {
		return ListUserModelsResult{}, err
	}

	return ListUserModelsResult{
		UserModels:    userModels,
		NextPageToken: nextPageToken,
	}, nil
}
