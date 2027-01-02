package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type GetAgent struct {
	ActorID string
	AgentID string
}

type GetAgentResult struct {
	Agent common.AgentResult
}

func (GetAgent) resultType() GetAgentResult {
	return GetAgentResult{}
}

type GetAgentHandler Handler[GetAgent, GetAgentResult]

type getAgentHandler struct {
	agentQuery Agent
}

func NewGetAgentHandler(
	agentQuery Agent,
) GetAgentHandler {
	return &getAgentHandler{
		agentQuery: agentQuery,
	}
}

func (h *getAgentHandler) Handle(
	ctx context.Context,
	qry GetAgent,
) (GetAgentResult, error) {
	actorID := vo.NewUserID(qry.ActorID)
	agentID, _ := vo.NewAgentID(qry.AgentID)

	agent, err := h.agentQuery.Find(ctx, agentID, AgentScope{
		UserID: actorID,
	})
	if err != nil {
		return GetAgentResult{}, err
	}
	if agent == nil {
		return GetAgentResult{}, common.ErrAgentNotFound
	}

	return GetAgentResult{
		Agent: *agent,
	}, nil
}
