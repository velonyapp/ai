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

	UserModelID string
}

type RemoveUserModelResult struct {
}

func (RemoveUserModel) resultType() RemoveUserModelResult {
	return RemoveUserModelResult{}
}

type RemoveUserModelHandler Handler[RemoveUserModel, RemoveUserModelResult]

type removeUserModelHandler struct {
	userRepo      repo.User
	modelRepo     repo.Model
	userModelRepo repo.UserModel
	userPolicy    *service.UserPolicy
	unitOfWork    port.UnitOfWork
}

func NewRemoveUserModelHandler(
	userRepo repo.User,
	modelRepo repo.Model,
	userModelRepo repo.UserModel,
	userPolicy *service.UserPolicy,
	unitOfWork port.UnitOfWork,
) RemoveUserModelHandler {
	return &removeUserModelHandler{
		userRepo:      userRepo,
		modelRepo:     modelRepo,
		userModelRepo: userModelRepo,
		userPolicy:    userPolicy,
		unitOfWork:    unitOfWork,
	}
}

func (h *removeUserModelHandler) Handle(
	ctx context.Context,
	cmd RemoveUserModel,
) (RemoveUserModelResult, error) {
	now := time.Now().UTC()

	actorID := vo.NewUserID(cmd.ActorID)

	actor, err := h.userRepo.FindByID(ctx, actorID)
	if err != nil {
		return RemoveUserModelResult{}, err
	}
	if actor == nil {
		return RemoveUserModelResult{}, common.ErrUserNotFound
	}

	userModelID, _ := vo.NewUserModelID(cmd.UserModelID)

	userModel, err := h.userModelRepo.FindByID(ctx, userModelID)
	if err != nil {
		return RemoveUserModelResult{}, err
	}
	if userModel == nil || !userModel.UserID().Equal(actor.ID()) {
		return RemoveUserModelResult{}, nil
	}

	model, err := h.modelRepo.FindByID(ctx, userModel.ModelID())
	if err != nil {
		return RemoveUserModelResult{}, err
	}
	if model != nil {
		if err := h.userPolicy.CanRemoveModel(actor, model); err != nil {
			if errors.Is(err, service.ErrCannotRemoveOwnedModel) {
				return RemoveUserModelResult{}, common.ErrCannotRemoveOwnedModel
			}

			return RemoveUserModelResult{}, err
		}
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
