package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type AgentScope struct {
	UserID vo.UserID
}

type Agent interface {
	Find(ctx context.Context, agentID vo.AgentID, scope AgentScope) (*common.AgentResult, error)
	BatchFind(ctx context.Context, agentIDs []vo.AgentID, scope AgentScope) (map[vo.AgentID]common.AgentResult, error)
}
