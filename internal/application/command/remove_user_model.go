package command

import (
	"context"
	"errors"
	"time"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/application/port"
	"github.com/velonyapp/ai/internal/domain/repo"
	"github.com/velonyapp/ai/internal/domain/service"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type RemoveUserModel struct {
	ActorID string

	UserID      string
	UserModelID string
}

type RemoveUserModelResult struct {
}

func (RemoveUserModel) resultType() RemoveUserModelResult {
	return RemoveUserModelResult{}
}

type RemoveUserModelHandler Handler[RemoveUserModel, RemoveUserModelResult]

type removeUserModelHandler struct {
	userModelRepo   repo.UserModel
	userModelPolicy *service.UserModelPolicy
	unitOfWork      port.UnitOfWork
}

func NewRemoveUserModelHandler(
	userModelRepo repo.UserModel,
	userModelPolicy *service.UserModelPolicy,
	unitOfWork port.UnitOfWork,
) RemoveUserModelHandler {
	return &removeUserModelHandler{
		userModelRepo:   userModelRepo,
		userModelPolicy: userModelPolicy,
		unitOfWork:      unitOfWork,
	}
}

func (h *removeUserModelHandler) Handle(
	ctx context.Context,
	cmd RemoveUserModel,
) (RemoveUserModelResult, error) {
	now := time.Now().UTC()

	actorID := vo.NewUserID(cmd.ActorID)
	targetUserID := vo.NewUserID(cmd.UserID)

	if err := h.userModelPolicy.CanRemove(actorID, targetUserID); err != nil {
		if errors.Is(err, service.ErrCannotRemoveUserModel) {
			return RemoveUserModelResult{}, common.ErrForbidden
		}

		return RemoveUserModelResult{}, err
	}

	userModelID, _ := vo.NewUserModelID(cmd.UserModelID)

	userModel, err := h.userModelRepo.FindByID(ctx, userModelID)
	if err != nil {
		return RemoveUserModelResult{}, err
	}
	if userModel == nil || !userModel.UserID().Equal(targetUserID) {
		return RemoveUserModelResult{}, nil
	}

	if err := userModel.Remove(now); err != nil {
		return RemoveUserModelResult{}, err
	}

	if err := h.unitOfWork.Do(ctx, func(ctx context.Context) error {
		if err := h.userModelRepo.Save(ctx, userModel); err != nil {
			if errors.Is(err, repo.ErrUserModelVersionConflict) {
				return common.ErrVersionConflict
			}

			return err
		}

		return nil
	}); err != nil {
		return RemoveUserModelResult{}, err
	}

	return RemoveUserModelResult{}, nil
}
