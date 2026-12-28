package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type ListUserAgents struct {
	UserID string

	PageSize  int32
	PageToken string
}

type ListUserAgentsResult struct {
	UserAgents    []common.UserAgentResult
	NextPageToken string
}

func (ListUserAgents) resultType() ListUserAgentsResult {
	return ListUserAgentsResult{}
}

type ListUserAgentsHandler Handler[ListUserAgents, ListUserAgentsResult]

type listUserAgentsHandler struct {
	userQuery      User
	userAgentQuery UserAgent
}

func NewListUserAgentsHandler(
	userQuery User,
	userAgentQuery UserAgent,
) ListUserAgentsHandler {
	return &listUserAgentsHandler{
		userQuery:      userQuery,
		userAgentQuery: userAgentQuery,
	}
}

func (h *listUserAgentsHandler) Handle(
	ctx context.Context,
	qry ListUserAgents,
) (ListUserAgentsResult, error) {
	userID := vo.NewUserID(qry.UserID)

	exists, err := h.userQuery.Exists(ctx, userID)
	if err != nil {
		return ListUserAgentsResult{}, err
	}
	if !exists {
		return ListUserAgentsResult{}, common.ErrUserNotFound
	}

	userAgents, nextPageToken, err := h.userAgentQuery.List(
		ctx,
		userID,
		qry.PageSize,
		qry.PageToken,
	)
	if err != nil {
		return ListUserAgentsResult{}, err
	}

	return ListUserAgentsResult{
		UserAgents:    userAgents,
		NextPageToken: nextPageToken,
	}, nil
}
