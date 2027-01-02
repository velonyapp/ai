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

type UpdateAgent struct {
	ActorID string

	AgentID              string
	Alias                *string
	Description          *string
	InternalSystemPrompt *string
	ExternalSystemPrompt *string
	Visibility           *string
}

type UpdateAgentResult struct {
	Agent common.AgentResult
}

func (UpdateAgent) resultType() UpdateAgentResult {
	return UpdateAgentResult{}
}

type UpdateAgentHandler Handler[UpdateAgent, UpdateAgentResult]

type updateAgentHandler struct {
	userRepo   repo.User
	agentRepo  repo.Agent
	userPolicy *service.UserPolicy
	unitOfWork port.UnitOfWork
}

func NewUpdateAgentHandler(
	userRepo repo.User,
	agentRepo repo.Agent,
	userPolicy *service.UserPolicy,
	unitOfWork port.UnitOfWork,
) UpdateAgentHandler {
	return &updateAgentHandler{
		userRepo:   userRepo,
		agentRepo:  agentRepo,
		userPolicy: userPolicy,
		unitOfWork: unitOfWork,
	}
}

func (h *updateAgentHandler) Handle(
	ctx context.Context,
	cmd UpdateAgent,
) (UpdateAgentResult, error) {
	now := time.Now().UTC()

	actorID := vo.NewUserID(cmd.ActorID)

	actor, err := h.userRepo.FindByID(ctx, actorID)
	if err != nil {
		return UpdateAgentResult{}, err
	}
	if actor == nil {
		return UpdateAgentResult{}, common.ErrUserNotFound
	}

	agentID, _ := vo.NewAgentID(cmd.AgentID)

	agent, err := h.agentRepo.FindByID(ctx, agentID)
	if err != nil {
		return UpdateAgentResult{}, err
	}
	if agent == nil {
		return UpdateAgentResult{}, common.ErrAgentNotFound
	}

	if err := h.userPolicy.CanViewAgent(actor, agent); err != nil {
		if errors.Is(err, service.ErrCannotViewAgent) {
			return UpdateAgentResult{}, common.ErrAgentNotFound
		}

		return UpdateAgentResult{}, err
	}

	if err := h.userPolicy.CanUpdateAgent(actor, agent); err != nil {
		if errors.Is(err, service.ErrCannotUpdateAgent) {
			return UpdateAgentResult{}, common.ErrForbidden
		}

		return UpdateAgentResult{}, err
	}

	if cmd.Alias != nil {
		alias, err := vo.NewAlias(*cmd.Alias)
		if err != nil {
			return UpdateAgentResult{}, common.ErrInvalidAgentAlias
		}

		if err := agent.ChangeAlias(alias, now); err != nil {
			return UpdateAgentResult{}, err
		}
	}
	if cmd.Description != nil {
		description, err := vo.NewDescription(*cmd.Description)
		if err != nil {
			return UpdateAgentResult{}, common.ErrInvalidAgentDescription
		}

		if err := agent.ChangeDescription(description, now); err != nil {
			return UpdateAgentResult{}, err
		}
	}
	if cmd.InternalSystemPrompt != nil {
		internalSystemPrompt, err := vo.NewSystemPrompt(*cmd.InternalSystemPrompt)
		if err != nil {
			return UpdateAgentResult{}, common.ErrInvalidAgentInternalSystemPrompt
		}

		if err := agent.ChangeInternalSystemPrompt(internalSystemPrompt, now); err != nil {
			return UpdateAgentResult{}, err
		}
	}
	if cmd.ExternalSystemPrompt != nil {
		externalSystemPrompt, err := vo.NewSystemPrompt(*cmd.ExternalSystemPrompt)
		if err != nil {
			return UpdateAgentResult{}, common.ErrInvalidAgentExternalSystemPrompt
		}

		if err := agent.ChangeExternalSystemPrompt(externalSystemPrompt, now); err != nil {
			return UpdateAgentResult{}, err
		}
	}
	if cmd.Visibility != nil {
		visibility, err := vo.NewVisibility(*cmd.Visibility)
		if err != nil {
			return UpdateAgentResult{}, common.ErrInvalidAgentVisibility
		}

		if err := agent.ChangeVisibility(visibility, now); err != nil {
			return UpdateAgentResult{}, err
		}
	}

	if err := h.unitOfWork.Do(ctx, func(ctx context.Context) error {
		if err := h.agentRepo.Save(ctx, agent); err != nil {
			if errors.Is(err, repo.ErrAgentVersionConflict) {
				return common.ErrVersionConflict
			}

			return err
		}

		return nil
	}); err != nil {
		return UpdateAgentResult{}, err
	}

	return UpdateAgentResult{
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
