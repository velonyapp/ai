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

type DeleteModel struct {
	ActorID string

	ModelID string
}

type DeleteModelResult struct {
}

func (DeleteModel) resultType() DeleteModelResult {
	return DeleteModelResult{}
}

type DeleteModelHandler Handler[DeleteModel, DeleteModelResult]

type deleteModelHandler struct {
	userRepo   repo.User
	modelRepo  repo.Model
	userPolicy *service.UserPolicy
	unitOfWork port.UnitOfWork
}

func NewDeleteModelHandler(
	userRepo repo.User,
	modelRepo repo.Model,
	userPolicy *service.UserPolicy,
	unitOfWork port.UnitOfWork,
) DeleteModelHandler {
	return &deleteModelHandler{
		userRepo:   userRepo,
		modelRepo:  modelRepo,
		userPolicy: userPolicy,
		unitOfWork: unitOfWork,
	}
}

func (h *deleteModelHandler) Handle(
	ctx context.Context,
	cmd DeleteModel,
) (DeleteModelResult, error) {
	now := time.Now().UTC()

	actorID := vo.NewUserID(cmd.ActorID)

	actor, err := h.userRepo.FindByID(ctx, actorID)
	if err != nil {
		return DeleteModelResult{}, err
	}
	if actor == nil {
		return DeleteModelResult{}, common.ErrUserNotFound
	}

	modelID, _ := vo.NewModelID(cmd.ModelID)

	model, err := h.modelRepo.FindByID(ctx, modelID)
	if err != nil {
		return DeleteModelResult{}, err
	}
	if model == nil {
		return DeleteModelResult{}, common.ErrModelNotFound
	}

	if err := h.userPolicy.CanViewModel(actor, model); err != nil {
		if errors.Is(err, service.ErrCannotViewModel) {
			return DeleteModelResult{}, common.ErrModelNotFound
		}

		return DeleteModelResult{}, err
	}

	if err := h.userPolicy.CanDeleteModel(actor, model); err != nil {
		if errors.Is(err, service.ErrCannotDeleteModel) {
			return DeleteModelResult{}, common.ErrForbidden
		}

		return DeleteModelResult{}, err
	}

	if err := model.Delete(now); err != nil {
		return DeleteModelResult{}, err
	}

	if err := h.unitOfWork.Do(ctx, func(ctx context.Context) error {
		if err := h.modelRepo.Save(ctx, model); err != nil {
			if errors.Is(err, repo.ErrModelVersionConflict) {
				return common.ErrVersionConflict
			}

			return err
		}

		return nil
	}); err != nil {
		return DeleteModelResult{}, err
	}

	return DeleteModelResult{}, nil
}
