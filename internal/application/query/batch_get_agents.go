package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type BatchGetAgents struct {
	ActorID  string
	AgentIDs []string
}

type BatchGetAgentsResult struct {
	Agents []common.AgentResult
}

func (BatchGetAgents) resultType() BatchGetAgentsResult {
	return BatchGetAgentsResult{}
}

type BatchGetAgentsHandler Handler[BatchGetAgents, BatchGetAgentsResult]

type batchGetAgentsHandler struct {
	agentQuery Agent
}

func NewBatchGetAgentsHandler(
	agentQuery Agent,
) BatchGetAgentsHandler {
	return &batchGetAgentsHandler{
		agentQuery: agentQuery,
	}
}

func (h *batchGetAgentsHandler) Handle(
	ctx context.Context,
	qry BatchGetAgents,
) (BatchGetAgentsResult, error) {
	agentIDs := make([]vo.AgentID, len(qry.AgentIDs))
	for i, agentID := range qry.AgentIDs {
		agentIDs[i], _ = vo.NewAgentID(agentID)
	}

	agents, err := h.agentQuery.BatchFind(ctx, agentIDs)
	if err != nil {
		return BatchGetAgentsResult{}, err
	}

	agentResults := make([]common.AgentResult, len(agentIDs))
	for i, agentID := range agentIDs {
		agent, ok := agents[agentID]
		if !ok {
			return BatchGetAgentsResult{}, common.ErrAgentNotFound
		}

		agentResults[i] = redactAgent(agent, qry.ActorID)
	}

	return BatchGetAgentsResult{
		Agents: agentResults,
	}, nil
}
