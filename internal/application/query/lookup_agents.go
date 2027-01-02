package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type LookupAgents struct {
	ActorID  string
	AgentIDs []string
}

type LookupAgentsResult struct {
	Agents map[string]common.AgentResult
}

func (LookupAgents) resultType() LookupAgentsResult {
	return LookupAgentsResult{}
}

type LookupAgentsHandler Handler[LookupAgents, LookupAgentsResult]

type lookupAgentsHandler struct {
	agentQuery Agent
}

func NewLookupAgentsHandler(
	agentQuery Agent,
) LookupAgentsHandler {
	return &lookupAgentsHandler{
		agentQuery: agentQuery,
	}
}

func (h *lookupAgentsHandler) Handle(
	ctx context.Context,
	qry LookupAgents,
) (LookupAgentsResult, error) {
	actorID := vo.NewUserID(qry.ActorID)

	agentIDs := make([]vo.AgentID, len(qry.AgentIDs))
	for i, agentID := range qry.AgentIDs {
		agentIDs[i], _ = vo.NewAgentID(agentID)
	}

	agents, err := h.agentQuery.BatchFind(ctx, agentIDs, AgentScope{
		UserID: actorID,
	})
	if err != nil {
		return LookupAgentsResult{}, err
	}

	agentResults := make(map[string]common.AgentResult, len(agents))
	for i, agentID := range agentIDs {
		agent, ok := agents[agentID]
		if !ok {
			continue
		}

		agentResults[qry.AgentIDs[i]] = agent
	}

	return LookupAgentsResult{
		Agents: agentResults,
	}, nil
}
