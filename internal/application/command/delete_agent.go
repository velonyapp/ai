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
	agentRepo   repo.Agent
	agentPolicy *service.AgentPolicy
	unitOfWork  port.UnitOfWork
}

func NewDeleteAgentHandler(
	agentRepo repo.Agent,
	agentPolicy *service.AgentPolicy,
	unitOfWork port.UnitOfWork,
) DeleteAgentHandler {
	return &deleteAgentHandler{
		agentRepo:   agentRepo,
		agentPolicy: agentPolicy,
		unitOfWork:  unitOfWork,
	}
}

func (h *deleteAgentHandler) Handle(
	ctx context.Context,
	cmd DeleteAgent,
) (DeleteAgentResult, error) {
	now := time.Now().UTC()

	actorID := vo.NewUserID(cmd.ActorID)

	agentID, _ := vo.NewAgentID(cmd.AgentID)

	agent, err := h.agentRepo.FindByID(ctx, agentID)
	if err != nil {
		return DeleteAgentResult{}, err
	}
	if agent == nil {
		return DeleteAgentResult{}, nil
	}

	if err := h.agentPolicy.CanDelete(actorID, agent); err != nil {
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
