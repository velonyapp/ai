package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type LookupUserAgents struct {
	ActorID  string
	UserID   string
	AgentIDs []string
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
	actorID := vo.NewUserID(qry.ActorID)
	userID := vo.NewUserID(qry.UserID)

	agentIDs := make([]vo.AgentID, len(qry.AgentIDs))
	for i, agentID := range qry.AgentIDs {
		agentIDs[i], _ = vo.NewAgentID(agentID)
	}

	userAgents, err := h.userAgentQuery.BatchFindByAgentIDs(ctx, userID, agentIDs, UserAgentScope{
		UserID: actorID,
	})
	if err != nil {
		return LookupUserAgentsResult{}, err
	}

	userAgentResults := make(map[string]common.UserAgentResult, len(userAgents))
	for i, agentID := range agentIDs {
		userAgent, ok := userAgents[agentID]
		if !ok {
			continue
		}

		userAgentResults[qry.AgentIDs[i]] = userAgent
	}

	return LookupUserAgentsResult{
		UserAgents: userAgentResults,
	}, nil
}
