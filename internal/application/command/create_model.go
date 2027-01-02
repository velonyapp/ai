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

type CreateModel struct {
	ActorID string

	DisplayName string
	Description string
	Provider    string
	BaseURL     string
	BaseModel   string
	APIKey      *string
	Visibility  string
}

type CreateModelResult struct {
	Model common.ModelResult
}

func (CreateModel) resultType() CreateModelResult {
	return CreateModelResult{}
}

type CreateModelHandler Handler[CreateModel, CreateModelResult]

type createModelHandler struct {
	modelRepo     repo.Model
	userRepo      repo.User
	userModelRepo repo.UserModel
	userPolicy    *service.UserPolicy
	apiKeyCipher  port.APIKeyCipher
	unitOfWork    port.UnitOfWork
}

func NewCreateModelHandler(
	modelRepo repo.Model,
	userRepo repo.User,
	userModelRepo repo.UserModel,
	userPolicy *service.UserPolicy,
	apiKeyCipher port.APIKeyCipher,
	unitOfWork port.UnitOfWork,
) CreateModelHandler {
	return &createModelHandler{
		modelRepo:     modelRepo,
		userRepo:      userRepo,
		userModelRepo: userModelRepo,
		userPolicy:    userPolicy,
		apiKeyCipher:  apiKeyCipher,
		unitOfWork:    unitOfWork,
	}
}

func (h *createModelHandler) Handle(
	ctx context.Context,
	cmd CreateModel,
) (CreateModelResult, error) {
	now := time.Now().UTC()

	actorID := vo.NewUserID(cmd.ActorID)

	actor, err := h.userRepo.FindByID(ctx, actorID)
	if err != nil {
		return CreateModelResult{}, err
	}
	if actor == nil {
		return CreateModelResult{}, common.ErrUserNotFound
	}

	if err := h.userPolicy.CanCreateModel(actor); err != nil {
		return CreateModelResult{}, err
	}

	displayName, err := vo.NewDisplayName(cmd.DisplayName)
	if err != nil {
		return CreateModelResult{}, common.ErrInvalidModelDisplayName
	}
	description, err := vo.NewDescription(cmd.Description)
	if err != nil {
		return CreateModelResult{}, common.ErrInvalidModelDescription
	}
	provider, err := vo.NewProvider(cmd.Provider)
	if err != nil {
		return CreateModelResult{}, common.ErrInvalidModelProvider
	}
	baseURL, err := vo.NewBaseURL(cmd.BaseURL)
	if err != nil {
		return CreateModelResult{}, common.ErrInvalidModelBaseURL
	}
	baseModel, err := vo.NewBaseModel(cmd.BaseModel)
	if err != nil {
		return CreateModelResult{}, common.ErrInvalidModelBaseModel
	}
	visibility, err := vo.NewVisibility(cmd.Visibility)
	if err != nil {
		return CreateModelResult{}, common.ErrInvalidModelVisibility
	}

	var encryptedAPIKey *vo.EncryptedAPIKey
	if cmd.APIKey != nil {
		apiKey, err := vo.NewAPIKey(*cmd.APIKey)
		if err != nil {
			return CreateModelResult{}, common.ErrInvalidModelAPIKey
		}

		encrypted, err := h.apiKeyCipher.Encrypt(ctx, apiKey)
		if err != nil {
			return CreateModelResult{}, err
		}
		encryptedAPIKey = &encrypted
	}

	model := entity.NewModel(
		actor.ID(),
		displayName,
		description,
		provider,
		baseURL,
		baseModel,
		encryptedAPIKey,
		visibility,
		now,
	)

	userModel := entity.NewUserModel(
		actor.ID(),
		model.ID(),
		now,
	)

	if err := h.unitOfWork.Do(ctx, func(ctx context.Context) error {
		if err := h.modelRepo.Save(ctx, model); err != nil {
			if errors.Is(err, repo.ErrModelVersionConflict) {
				return common.ErrVersionConflict
			}

			return err
		}

		if err := h.userModelRepo.Save(ctx, userModel); err != nil {
			if errors.Is(err, repo.ErrUserModelVersionConflict) {
				return common.ErrVersionConflict
			}

			return err
		}

		return nil
	}); err != nil {
		return CreateModelResult{}, err
	}

	return CreateModelResult{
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
