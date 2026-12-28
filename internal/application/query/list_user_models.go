package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type ListUserModels struct {
	UserID string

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
	userQuery      User
	userModelQuery UserModel
}

func NewListUserModelsHandler(
	userQuery User,
	userModelQuery UserModel,
) ListUserModelsHandler {
	return &listUserModelsHandler{
		userQuery:      userQuery,
		userModelQuery: userModelQuery,
	}
}

func (h *listUserModelsHandler) Handle(
	ctx context.Context,
	qry ListUserModels,
) (ListUserModelsResult, error) {
	userID := vo.NewUserID(qry.UserID)

	exists, err := h.userQuery.Exists(ctx, userID)
	if err != nil {
		return ListUserModelsResult{}, err
	}
	if !exists {
		return ListUserModelsResult{}, common.ErrUserNotFound
	}

	userModels, nextPageToken, err := h.userModelQuery.List(
		ctx,
		userID,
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
