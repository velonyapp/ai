package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type GetUserModel struct {
	ActorID     string
	UserID      string
	UserModelID string
}

type GetUserModelResult struct {
	UserModel common.UserModelResult
}

func (GetUserModel) resultType() GetUserModelResult {
	return GetUserModelResult{}
}

type GetUserModelHandler Handler[GetUserModel, GetUserModelResult]

type getUserModelHandler struct {
	userModelQuery UserModel
}

func NewGetUserModelHandler(
	userModelQuery UserModel,
) GetUserModelHandler {
	return &getUserModelHandler{
		userModelQuery: userModelQuery,
	}
}

func (h *getUserModelHandler) Handle(
	ctx context.Context,
	qry GetUserModel,
) (GetUserModelResult, error) {
	actorID := vo.NewUserID(qry.ActorID)
	userID := vo.NewUserID(qry.UserID)
	userModelID, _ := vo.NewUserModelID(qry.UserModelID)

	userModel, err := h.userModelQuery.Find(ctx, userID, userModelID, UserModelScope{
		UserID: actorID,
	})
	if err != nil {
		return GetUserModelResult{}, err
	}
	if userModel == nil {
		return GetUserModelResult{}, common.ErrUserModelNotFound
	}

	return GetUserModelResult{
		UserModel: *userModel,
	}, nil
}
