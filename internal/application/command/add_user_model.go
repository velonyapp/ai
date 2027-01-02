package command

import (
	"context"
	"errors"
	"time"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/application/port"
	"github.com/velonyapp/ai/internal/domain/entity"
	"github.com/velonyapp/ai/internal/domain/repo"
	"github.com/velonyapp/ai/internal/domain/service"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type AddUserModel struct {
	ActorID string

	ModelID string
}

type AddUserModelResult struct {
	UserModel common.UserModelResult
}

func (AddUserModel) resultType() AddUserModelResult {
	return AddUserModelResult{}
}

type AddUserModelHandler Handler[AddUserModel, AddUserModelResult]

type addUserModelHandler struct {
	userRepo      repo.User
	modelRepo     repo.Model
	userModelRepo repo.UserModel
	userPolicy    *service.UserPolicy
	unitOfWork    port.UnitOfWork
}

func NewAddUserModelHandler(
	userRepo repo.User,
	modelRepo repo.Model,
	userModelRepo repo.UserModel,
	userPolicy *service.UserPolicy,
	unitOfWork port.UnitOfWork,
) AddUserModelHandler {
	return &addUserModelHandler{
		userRepo:      userRepo,
		modelRepo:     modelRepo,
		userModelRepo: userModelRepo,
		userPolicy:    userPolicy,
		unitOfWork:    unitOfWork,
	}
}

func (h *addUserModelHandler) Handle(
	ctx context.Context,
	cmd AddUserModel,
) (AddUserModelResult, error) {
	now := time.Now().UTC()

	actorID := vo.NewUserID(cmd.ActorID)

	actor, err := h.userRepo.FindByID(ctx, actorID)
	if err != nil {
		return AddUserModelResult{}, err
	}
	if actor == nil {
		return AddUserModelResult{}, common.ErrUserNotFound
	}

	modelID, _ := vo.NewModelID(cmd.ModelID)

	model, err := h.modelRepo.FindByID(ctx, modelID)
	if err != nil {
		return AddUserModelResult{}, err
	}
	if model == nil {
		return AddUserModelResult{}, common.ErrModelNotFound
	}

	if err := h.userPolicy.CanAddModel(actor, model); err != nil {
		if errors.Is(err, service.ErrCannotAddModel) {
			return AddUserModelResult{}, common.ErrModelNotFound
		}

		return AddUserModelResult{}, err
	}

	existing, err := h.userModelRepo.FindByUserIDAndModelID(ctx, actor.ID(), model.ID())
	if err != nil {
		return AddUserModelResult{}, err
	}
	if existing != nil {
		return AddUserModelResult{
			UserModel: common.UserModelResult{
				ID:         existing.ID().String(),
				UserID:     existing.UserID().String(),
				ModelID:    existing.ModelID().String(),
				CreateTime: existing.CreateTime(),
				UpdateTime: existing.UpdateTime(),
			},
		}, nil
	}

	userModel := entity.NewUserModel(
		actor.ID(),
		model.ID(),
		now,
	)

	if err := h.unitOfWork.Do(ctx, func(ctx context.Context) error {
		if err := h.userModelRepo.Save(ctx, userModel); err != nil {
			if errors.Is(err, repo.ErrUserModelVersionConflict) {
				return common.ErrVersionConflict
			}

			return err
		}

		return nil
	}); err != nil {
		if errors.Is(err, repo.ErrUserModelAlreadyExists) {
			existing, findErr := h.userModelRepo.FindByUserIDAndModelID(ctx, actor.ID(), model.ID())
			if findErr != nil {
				return AddUserModelResult{}, findErr
			}
			if existing != nil {
				return AddUserModelResult{
					UserModel: common.UserModelResult{
						ID:         existing.ID().String(),
						UserID:     existing.UserID().String(),
						ModelID:    existing.ModelID().String(),
						CreateTime: existing.CreateTime(),
						UpdateTime: existing.UpdateTime(),
					},
				}, nil
			}
		}

		return AddUserModelResult{}, err
	}

	return AddUserModelResult{
		UserModel: common.UserModelResult{
			ID:         userModel.ID().String(),
			UserID:     userModel.UserID().String(),
			ModelID:    userModel.ModelID().String(),
			CreateTime: userModel.CreateTime(),
			UpdateTime: userModel.UpdateTime(),
		},
	}, nil
}
