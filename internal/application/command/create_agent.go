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

type CreateAgent struct {
	ActorID string

	Alias                string
	Description          string
	InternalSystemPrompt string
	ExternalSystemPrompt string
	Visibility           string
}

type CreateAgentResult struct {
	Agent common.AgentResult
}

func (CreateAgent) resultType() CreateAgentResult {
	return CreateAgentResult{}
}

type CreateAgentHandler Handler[CreateAgent, CreateAgentResult]

type createAgentHandler struct {
	agentRepo     repo.Agent
	userRepo      repo.User
	userAgentRepo repo.UserAgent
	userPolicy    *service.UserPolicy
	unitOfWork    port.UnitOfWork
}

func NewCreateAgentHandler(
	agentRepo repo.Agent,
	userRepo repo.User,
	userAgentRepo repo.UserAgent,
	userPolicy *service.UserPolicy,
	unitOfWork port.UnitOfWork,
) CreateAgentHandler {
	return &createAgentHandler{
		agentRepo:     agentRepo,
		userRepo:      userRepo,
		userAgentRepo: userAgentRepo,
		userPolicy:    userPolicy,
		unitOfWork:    unitOfWork,
	}
}

func (h *createAgentHandler) Handle(
	ctx context.Context,
	cmd CreateAgent,
) (CreateAgentResult, error) {
	now := time.Now().UTC()

	actorID := vo.NewUserID(cmd.ActorID)

	actor, err := h.userRepo.FindByID(ctx, actorID)
	if err != nil {
		return CreateAgentResult{}, err
	}
	if actor == nil {
		return CreateAgentResult{}, common.ErrUserNotFound
	}

	if err := h.userPolicy.CanCreateAgent(actor); err != nil {
		return CreateAgentResult{}, err
	}

	alias, err := vo.NewAlias(cmd.Alias)
	if err != nil {
		return CreateAgentResult{}, common.ErrInvalidAgentAlias
	}
	description, err := vo.NewDescription(cmd.Description)
	if err != nil {
		return CreateAgentResult{}, common.ErrInvalidAgentDescription
	}
	internalSystemPrompt, err := vo.NewSystemPrompt(cmd.InternalSystemPrompt)
	if err != nil {
		return CreateAgentResult{}, common.ErrInvalidAgentInternalSystemPrompt
	}
	externalSystemPrompt, err := vo.NewSystemPrompt(cmd.ExternalSystemPrompt)
	if err != nil {
		return CreateAgentResult{}, common.ErrInvalidAgentExternalSystemPrompt
	}
	visibility, err := vo.NewVisibility(cmd.Visibility)
	if err != nil {
		return CreateAgentResult{}, common.ErrInvalidAgentVisibility
	}

	agent := entity.NewAgent(
		actor.ID(),
		alias,
		description,
		internalSystemPrompt,
		externalSystemPrompt,
		visibility,
		now,
	)

	userAgent := entity.NewUserAgent(
		actor.ID(),
		agent.ID(),
		now,
	)

	if err := h.unitOfWork.Do(ctx, func(ctx context.Context) error {
		if err := h.agentRepo.Save(ctx, agent); err != nil {
			if errors.Is(err, repo.ErrAgentVersionConflict) {
				return common.ErrVersionConflict
			}

			return err
		}

		if err := h.userAgentRepo.Save(ctx, userAgent); err != nil {
			if errors.Is(err, repo.ErrUserAgentVersionConflict) {
				return common.ErrVersionConflict
			}

			return err
		}

		return nil
	}); err != nil {
		return CreateAgentResult{}, err
	}

	return CreateAgentResult{
		Agent: common.AgentResult{
			ID:                   agent.ID().String(),
			UserID:               agent.UserID().String(),
			Alias:                agent.Alias().String(),
			Description:          agent.Description().String(),
			InternalSystemPrompt: agent.InternalSystemPrompt().String(),
			ExternalSystemPrompt: agent.ExternalSystemPrompt().String(),
			Visibility:           agent.Visibility().String(),
			CreateTime:           agent.CreateTime(),
			UpdateTime:           agent.UpdateTime(),
		},
	}, nil
}
