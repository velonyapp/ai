package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type UserAgentScope struct {
	UserID vo.UserID
}

type UserAgent interface {
	Find(ctx context.Context, userID vo.UserID, userAgentID vo.UserAgentID, scope UserAgentScope) (*common.UserAgentResult, error)
	BatchFind(ctx context.Context, userID vo.UserID, userAgentIDs []vo.UserAgentID, scope UserAgentScope) (map[vo.UserAgentID]common.UserAgentResult, error)
	BatchFindByAgentIDs(ctx context.Context, userID vo.UserID, agentIDs []vo.AgentID, scope UserAgentScope) (map[vo.AgentID]common.UserAgentResult, error)
	List(ctx context.Context, userID vo.UserID, scope UserAgentScope, pageSize int32, pageToken string) ([]common.UserAgentResult, string, error)
}
