package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type LookupUserAgents struct {
	UserID       string
	UserAgentIDs []string
}

type LookupUserAgentsResult struct {
	UserAgents map[string]common.UserAgentResult
}

func (LookupUserAgents) resultType() LookupUserAgentsResult {
	return LookupUserAgentsResult{}
}

type LookupUserAgentsHandler Handler[LookupUserAgents, LookupUserAgentsResult]

type lookupUserAgentsHandler struct {
	userAgentQuery UserAgent
}

func NewLookupUserAgentsHandler(
	userAgentQuery UserAgent,
) LookupUserAgentsHandler {
	return &lookupUserAgentsHandler{
		userAgentQuery: userAgentQuery,
	}
}

func (h *lookupUserAgentsHandler) Handle(
	ctx context.Context,
	qry LookupUserAgents,
) (LookupUserAgentsResult, error) {
	userID := vo.NewUserID(qry.UserID)

	userAgentIDs := make([]vo.UserAgentID, len(qry.UserAgentIDs))
	for i, userAgentID := range qry.UserAgentIDs {
		userAgentIDs[i], _ = vo.NewUserAgentID(userAgentID)
	}

	userAgents, err := h.userAgentQuery.BatchFind(ctx, userID, userAgentIDs)
	if err != nil {
		return LookupUserAgentsResult{}, err
	}

	userAgentResults := make(map[string]common.UserAgentResult, len(userAgents))
	for i, userAgentID := range userAgentIDs {
		userAgent, ok := userAgents[userAgentID]
		if !ok {
			continue
		}

		userAgentResults[qry.UserAgentIDs[i]] = userAgent
	}

	return LookupUserAgentsResult{
		UserAgents: userAgentResults,
	}, nil
}
