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

type AddUserAgent struct {
	ActorID string

	UserID  string
	AgentID string
}

type AddUserAgentResult struct {
	UserAgent common.UserAgentResult
}

func (AddUserAgent) resultType() AddUserAgentResult {
	return AddUserAgentResult{}
}

type AddUserAgentHandler Handler[AddUserAgent, AddUserAgentResult]

type addUserAgentHandler struct {
	userRepo        repo.User
	agentRepo       repo.Agent
	userAgentRepo   repo.UserAgent
	userAgentPolicy *service.UserAgentPolicy
	unitOfWork      port.UnitOfWork
}

func NewAddUserAgentHandler(
	userRepo repo.User,
	agentRepo repo.Agent,
	userAgentRepo repo.UserAgent,
	userAgentPolicy *service.UserAgentPolicy,
	unitOfWork port.UnitOfWork,
) AddUserAgentHandler {
	return &addUserAgentHandler{
		userRepo:        userRepo,
		agentRepo:       agentRepo,
		userAgentRepo:   userAgentRepo,
		userAgentPolicy: userAgentPolicy,
		unitOfWork:      unitOfWork,
	}
}

func (h *addUserAgentHandler) Handle(
	ctx context.Context,
	cmd AddUserAgent,
) (AddUserAgentResult, error) {
	now := time.Now().UTC()

	actorID := vo.NewUserID(cmd.ActorID)
	targetUserID := vo.NewUserID(cmd.UserID)

	if err := h.userAgentPolicy.CanAdd(actorID, targetUserID); err != nil {
		if errors.Is(err, service.ErrCannotAddUserAgent) {
			return AddUserAgentResult{}, common.ErrForbidden
		}

		return AddUserAgentResult{}, err
	}

	user, err := h.userRepo.FindByID(ctx, targetUserID)
	if err != nil {
		return AddUserAgentResult{}, err
	}
	if user == nil {
		return AddUserAgentResult{}, common.ErrUserNotFound
	}

	agentID, _ := vo.NewAgentID(cmd.AgentID)

	agent, err := h.agentRepo.FindByID(ctx, agentID)
	if err != nil {
		return AddUserAgentResult{}, err
	}
	if agent == nil {
		return AddUserAgentResult{}, common.ErrAgentNotFound
	}

	existing, err := h.userAgentRepo.FindByUserIDAndAgentID(ctx, user.ID(), agent.ID())
	if err != nil {
		return AddUserAgentResult{}, err
	}
	if existing != nil {
		return AddUserAgentResult{
			UserAgent: common.UserAgentResult{
				ID:         existing.ID().String(),
				UserID:     existing.UserID().String(),
				AgentID:    existing.AgentID().String(),
				CreateTime: existing.CreateTime(),
				UpdateTime: existing.UpdateTime(),
			},
		}, nil
	}

	userAgent := entity.NewUserAgent(
		user.ID(),
		agent.ID(),
		now,
	)

	if err := h.unitOfWork.Do(ctx, func(ctx context.Context) error {
		if err := h.userAgentRepo.Save(ctx, userAgent); err != nil {
			if errors.Is(err, repo.ErrUserAgentVersionConflict) {
				return common.ErrVersionConflict
			}

			return err
		}

		return nil
	}); err != nil {
		if errors.Is(err, repo.ErrUserAgentAlreadyExists) {
			existing, findErr := h.userAgentRepo.FindByUserIDAndAgentID(ctx, user.ID(), agent.ID())
			if findErr != nil {
				return AddUserAgentResult{}, findErr
			}
			if existing != nil {
				return AddUserAgentResult{
					UserAgent: common.UserAgentResult{
						ID:         existing.ID().String(),
						UserID:     existing.UserID().String(),
						AgentID:    existing.AgentID().String(),
						CreateTime: existing.CreateTime(),
						UpdateTime: existing.UpdateTime(),
					},
				}, nil
			}
		}

		return AddUserAgentResult{}, err
	}

	return AddUserAgentResult{
		UserAgent: common.UserAgentResult{
			ID:         userAgent.ID().String(),
			UserID:     userAgent.UserID().String(),
			AgentID:    userAgent.AgentID().String(),
			CreateTime: userAgent.CreateTime(),
			UpdateTime: userAgent.UpdateTime(),
		},
	}, nil
}
