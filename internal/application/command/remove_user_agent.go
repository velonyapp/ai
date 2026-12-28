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

type RemoveUserAgent struct {
	ActorID string

	UserAgentID string
}

type RemoveUserAgentResult struct {
}

func (RemoveUserAgent) resultType() RemoveUserAgentResult {
	return RemoveUserAgentResult{}
}

type RemoveUserAgentHandler Handler[RemoveUserAgent, RemoveUserAgentResult]

type removeUserAgentHandler struct {
	userRepo      repo.User
	agentRepo     repo.Agent
	userAgentRepo repo.UserAgent
	userPolicy    *service.UserPolicy
	unitOfWork    port.UnitOfWork
}

func NewRemoveUserAgentHandler(
	userRepo repo.User,
	agentRepo repo.Agent,
	userAgentRepo repo.UserAgent,
	userPolicy *service.UserPolicy,
	unitOfWork port.UnitOfWork,
) RemoveUserAgentHandler {
	return &removeUserAgentHandler{
		userRepo:      userRepo,
		agentRepo:     agentRepo,
		userAgentRepo: userAgentRepo,
		userPolicy:    userPolicy,
		unitOfWork:    unitOfWork,
	}
}

func (h *removeUserAgentHandler) Handle(
	ctx context.Context,
	cmd RemoveUserAgent,
) (RemoveUserAgentResult, error) {
	now := time.Now().UTC()

	actorID := vo.NewUserID(cmd.ActorID)

	actor, err := h.userRepo.FindByID(ctx, actorID)
	if err != nil {
		return RemoveUserAgentResult{}, err
	}
	if actor == nil {
		return RemoveUserAgentResult{}, common.ErrUserNotFound
	}

	userAgentID, _ := vo.NewUserAgentID(cmd.UserAgentID)

	userAgent, err := h.userAgentRepo.FindByID(ctx, userAgentID)
	if err != nil {
		return RemoveUserAgentResult{}, err
	}
	if userAgent == nil || !userAgent.UserID().Equal(actor.ID()) {
		return RemoveUserAgentResult{}, nil
	}

	agent, err := h.agentRepo.FindByID(ctx, userAgent.AgentID())
	if err != nil {
		return RemoveUserAgentResult{}, err
	}
	if agent != nil {
		if err := h.userPolicy.CanRemoveAgent(actor, agent); err != nil {
			if errors.Is(err, service.ErrCannotRemoveOwnedAgent) {
				return RemoveUserAgentResult{}, common.ErrCannotRemoveOwnedAgent
			}

			return RemoveUserAgentResult{}, err
		}
	}

	if err := userAgent.Remove(now); err != nil {
		return RemoveUserAgentResult{}, err
	}

	if err := h.unitOfWork.Do(ctx, func(ctx context.Context) error {
		if err := h.userAgentRepo.Save(ctx, userAgent); err != nil {
			if errors.Is(err, repo.ErrUserAgentVersionConflict) {
				return common.ErrVersionConflict
			}

			return err
		}

		return nil
	}); err != nil {
		return RemoveUserAgentResult{}, err
	}

	return RemoveUserAgentResult{}, nil
}
