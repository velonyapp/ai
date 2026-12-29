package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type ListUserAgents struct {
	UserID string

	AgentID *string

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
	userAgentQuery UserAgent
}

func NewListUserAgentsHandler(
	userAgentQuery UserAgent,
) ListUserAgentsHandler {
	return &listUserAgentsHandler{
		userAgentQuery: userAgentQuery,
	}
}

func (h *listUserAgentsHandler) Handle(
	ctx context.Context,
	qry ListUserAgents,
) (ListUserAgentsResult, error) {
	userID := vo.NewUserID(qry.UserID)

	var filter UserAgentFilter
	if qry.AgentID != nil {
		agentID, _ := vo.NewAgentID(*qry.AgentID)
		filter.AgentID = &agentID
	}

	userAgents, nextPageToken, err := h.userAgentQuery.List(
		ctx,
		userID,
		filter,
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
