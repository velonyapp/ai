package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type BatchGetUserAgents struct {
	ActorID      string
	UserID       string
	UserAgentIDs []string
}

type BatchGetUserAgentsResult struct {
	UserAgents []common.UserAgentResult
}

func (BatchGetUserAgents) resultType() BatchGetUserAgentsResult {
	return BatchGetUserAgentsResult{}
}

type BatchGetUserAgentsHandler Handler[BatchGetUserAgents, BatchGetUserAgentsResult]

type batchGetUserAgentsHandler struct {
	userAgentQuery UserAgent
}

func NewBatchGetUserAgentsHandler(
	userAgentQuery UserAgent,
) BatchGetUserAgentsHandler {
	return &batchGetUserAgentsHandler{
		userAgentQuery: userAgentQuery,
	}
}

func (h *batchGetUserAgentsHandler) Handle(
	ctx context.Context,
	qry BatchGetUserAgents,
) (BatchGetUserAgentsResult, error) {
	actorID := vo.NewUserID(qry.ActorID)
	userID := vo.NewUserID(qry.UserID)

	userAgentIDs := make([]vo.UserAgentID, len(qry.UserAgentIDs))
	for i, userAgentID := range qry.UserAgentIDs {
		userAgentIDs[i], _ = vo.NewUserAgentID(userAgentID)
	}

	userAgents, err := h.userAgentQuery.BatchFind(ctx, userID, userAgentIDs, UserAgentScope{
		UserID: actorID,
	})
	if err != nil {
		return BatchGetUserAgentsResult{}, err
	}

	userAgentResults := make([]common.UserAgentResult, len(userAgentIDs))
	for i, userAgentID := range userAgentIDs {
		userAgent, ok := userAgents[userAgentID]
		if !ok {
			return BatchGetUserAgentsResult{}, common.ErrUserAgentNotFound
		}

		userAgentResults[i] = userAgent
	}

	return BatchGetUserAgentsResult{
		UserAgents: userAgentResults,
	}, nil
}
