package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type Agent interface {
	Find(ctx context.Context, agentID vo.AgentID) (*common.AgentResult, error)
	BatchFind(ctx context.Context, agentIDs []vo.AgentID) (map[vo.AgentID]common.AgentResult, error)
}

func redactAgent(agent common.AgentResult, actorID string) common.AgentResult {
	if agent.UserID == actorID {
		return agent
	}

	if agent.InternalSystemPromptVisibility != vo.AgentPromptVisibilityPublic.String() {
		agent.InternalSystemPrompt = nil
	}
	if agent.ExternalSystemPromptVisibility != vo.AgentPromptVisibilityPublic.String() {
		agent.ExternalSystemPrompt = nil
	}

	return agent
}
