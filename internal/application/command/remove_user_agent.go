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

	UserID      string
	UserAgentID string
}

type RemoveUserAgentResult struct {
}

func (RemoveUserAgent) resultType() RemoveUserAgentResult {
	return RemoveUserAgentResult{}
}

type RemoveUserAgentHandler Handler[RemoveUserAgent, RemoveUserAgentResult]

type removeUserAgentHandler struct {
	userAgentRepo   repo.UserAgent
	userAgentPolicy *service.UserAgentPolicy
	unitOfWork      port.UnitOfWork
}

func NewRemoveUserAgentHandler(
	userAgentRepo repo.UserAgent,
	userAgentPolicy *service.UserAgentPolicy,
	unitOfWork port.UnitOfWork,
) RemoveUserAgentHandler {
	return &removeUserAgentHandler{
		userAgentRepo:   userAgentRepo,
		userAgentPolicy: userAgentPolicy,
		unitOfWork:      unitOfWork,
	}
}

func (h *removeUserAgentHandler) Handle(
	ctx context.Context,
	cmd RemoveUserAgent,
) (RemoveUserAgentResult, error) {
	now := time.Now().UTC()

	actorID := vo.NewUserID(cmd.ActorID)
	targetUserID := vo.NewUserID(cmd.UserID)

	if err := h.userAgentPolicy.CanRemove(actorID, targetUserID); err != nil {
		if errors.Is(err, service.ErrCannotRemoveUserAgent) {
			return RemoveUserAgentResult{}, common.ErrForbidden
		}

		return RemoveUserAgentResult{}, err
	}

	userAgentID, _ := vo.NewUserAgentID(cmd.UserAgentID)

	userAgent, err := h.userAgentRepo.FindByID(ctx, userAgentID)
	if err != nil {
		return RemoveUserAgentResult{}, err
	}
	if userAgent == nil || !userAgent.UserID().Equal(targetUserID) {
		return RemoveUserAgentResult{}, nil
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
