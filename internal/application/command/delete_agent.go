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

type DeleteAgent struct {
	ActorID string

	AgentID string
}

type DeleteAgentResult struct {
}

func (DeleteAgent) resultType() DeleteAgentResult {
	return DeleteAgentResult{}
}

type DeleteAgentHandler Handler[DeleteAgent, DeleteAgentResult]

type deleteAgentHandler struct {
	userRepo   repo.User
	agentRepo  repo.Agent
	userPolicy *service.UserPolicy
	unitOfWork port.UnitOfWork
}

func NewDeleteAgentHandler(
	userRepo repo.User,
	agentRepo repo.Agent,
	userPolicy *service.UserPolicy,
	unitOfWork port.UnitOfWork,
) DeleteAgentHandler {
	return &deleteAgentHandler{
		userRepo:   userRepo,
		agentRepo:  agentRepo,
		userPolicy: userPolicy,
		unitOfWork: unitOfWork,
	}
}

func (h *deleteAgentHandler) Handle(
	ctx context.Context,
	cmd DeleteAgent,
) (DeleteAgentResult, error) {
	now := time.Now().UTC()

	actorID := vo.NewUserID(cmd.ActorID)

	actor, err := h.userRepo.FindByID(ctx, actorID)
	if err != nil {
		return DeleteAgentResult{}, err
	}
	if actor == nil {
		return DeleteAgentResult{}, common.ErrUserNotFound
	}

	agentID, _ := vo.NewAgentID(cmd.AgentID)

	agent, err := h.agentRepo.FindByID(ctx, agentID)
	if err != nil {
		return DeleteAgentResult{}, err
	}
	if agent == nil {
		return DeleteAgentResult{}, common.ErrAgentNotFound
	}

	if err := h.userPolicy.CanViewAgent(actor, agent); err != nil {
		if errors.Is(err, service.ErrCannotViewAgent) {
			return DeleteAgentResult{}, common.ErrAgentNotFound
		}

		return DeleteAgentResult{}, err
	}

	if err := h.userPolicy.CanDeleteAgent(actor, agent); err != nil {
		if errors.Is(err, service.ErrCannotDeleteAgent) {
			return DeleteAgentResult{}, common.ErrForbidden
		}

		return DeleteAgentResult{}, err
	}

	if err := agent.Delete(now); err != nil {
		return DeleteAgentResult{}, err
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
		return DeleteAgentResult{}, err
	}

	return DeleteAgentResult{}, nil
}
