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

type UpdateModel struct {
	ActorID string

	ModelID      string
	DisplayName  *string
	Description  *string
	Provider     *string
	BaseURL      *string
	BaseModel    *string
	UpdateAPIKey bool
	APIKey       *string
	Visibility   *string
}

type UpdateModelResult struct {
	Model common.ModelResult
}

func (UpdateModel) resultType() UpdateModelResult {
	return UpdateModelResult{}
}

type UpdateModelHandler Handler[UpdateModel, UpdateModelResult]

type updateModelHandler struct {
	userRepo     repo.User
	modelRepo    repo.Model
	userPolicy   *service.UserPolicy
	apiKeyCipher port.APIKeyCipher
	unitOfWork   port.UnitOfWork
}

func NewUpdateModelHandler(
	userRepo repo.User,
	modelRepo repo.Model,
	userPolicy *service.UserPolicy,
	apiKeyCipher port.APIKeyCipher,
	unitOfWork port.UnitOfWork,
) UpdateModelHandler {
	return &updateModelHandler{
		userRepo:     userRepo,
		modelRepo:    modelRepo,
		userPolicy:   userPolicy,
		apiKeyCipher: apiKeyCipher,
		unitOfWork:   unitOfWork,
	}
}

func (h *updateModelHandler) Handle(
	ctx context.Context,
	cmd UpdateModel,
) (UpdateModelResult, error) {
	now := time.Now().UTC()

	actorID := vo.NewUserID(cmd.ActorID)

	actor, err := h.userRepo.FindByID(ctx, actorID)
	if err != nil {
		return UpdateModelResult{}, err
	}
	if actor == nil {
		return UpdateModelResult{}, common.ErrUserNotFound
	}

	modelID, _ := vo.NewModelID(cmd.ModelID)

	model, err := h.modelRepo.FindByID(ctx, modelID)
	if err != nil {
		return UpdateModelResult{}, err
	}
	if model == nil {
		return UpdateModelResult{}, common.ErrModelNotFound
	}

	if err := h.userPolicy.CanViewModel(actor, model); err != nil {
		if errors.Is(err, service.ErrCannotViewModel) {
			return UpdateModelResult{}, common.ErrModelNotFound
		}

		return UpdateModelResult{}, err
	}

	if err := h.userPolicy.CanUpdateModel(actor, model); err != nil {
		if errors.Is(err, service.ErrCannotUpdateModel) {
			return UpdateModelResult{}, common.ErrForbidden
		}

		return UpdateModelResult{}, err
	}

	if cmd.DisplayName != nil {
		displayName, err := vo.NewDisplayName(*cmd.DisplayName)
		if err != nil {
			return UpdateModelResult{}, common.ErrInvalidModelDisplayName
		}

		if err := model.ChangeDisplayName(displayName, now); err != nil {
			return UpdateModelResult{}, err
		}
	}
	if cmd.Description != nil {
		description, err := vo.NewDescription(*cmd.Description)
		if err != nil {
			return UpdateModelResult{}, common.ErrInvalidModelDescription
		}

		if err := model.ChangeDescription(description, now); err != nil {
			return UpdateModelResult{}, err
		}
	}
	if cmd.Provider != nil {
		provider, err := vo.NewProvider(*cmd.Provider)
		if err != nil {
			return UpdateModelResult{}, common.ErrInvalidModelProvider
		}

		if err := model.ChangeProvider(provider, now); err != nil {
			return UpdateModelResult{}, err
		}
	}
	if cmd.BaseURL != nil {
		baseURL, err := vo.NewBaseURL(*cmd.BaseURL)
		if err != nil {
			return UpdateModelResult{}, common.ErrInvalidModelBaseURL
		}

		if err := model.ChangeBaseURL(baseURL, now); err != nil {
			return UpdateModelResult{}, err
		}
	}
	if cmd.BaseModel != nil {
		baseModel, err := vo.NewBaseModel(*cmd.BaseModel)
		if err != nil {
			return UpdateModelResult{}, common.ErrInvalidModelBaseModel
		}

		if err := model.ChangeBaseModel(baseModel, now); err != nil {
			return UpdateModelResult{}, err
		}
	}
	if cmd.UpdateAPIKey {
		var encryptedAPIKey *vo.EncryptedAPIKey
		if cmd.APIKey != nil {
			apiKey, err := vo.NewAPIKey(*cmd.APIKey)
			if err != nil {
				return UpdateModelResult{}, common.ErrInvalidModelAPIKey
			}

			encrypted, err := h.apiKeyCipher.Encrypt(ctx, apiKey)
			if err != nil {
				return UpdateModelResult{}, err
			}
			encryptedAPIKey = &encrypted
		}

		if err := model.ChangeAPIKey(encryptedAPIKey, now); err != nil {
			return UpdateModelResult{}, err
		}
	}
	if cmd.Visibility != nil {
		visibility, err := vo.NewVisibility(*cmd.Visibility)
		if err != nil {
			return UpdateModelResult{}, common.ErrInvalidModelVisibility
		}

		if err := model.ChangeVisibility(visibility, now); err != nil {
			return UpdateModelResult{}, err
		}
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
		return UpdateModelResult{}, err
	}

	return UpdateModelResult{
		Model: common.ModelResult{
			ID:          model.ID().String(),
			UserID:      model.UserID().String(),
			DisplayName: model.DisplayName().String(),
			Description: model.Description().String(),
			Provider:    model.Provider().String(),
			BaseURL:     model.BaseURL().String(),
			BaseModel:   model.BaseModel().String(),
			APIKeySet:   model.APIKeySet(),
			Visibility:  model.Visibility().String(),
			CreateTime:  model.CreateTime(),
			UpdateTime:  model.UpdateTime(),
		},
	}, nil
}
