package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type UserAgent interface {
	Find(ctx context.Context, userID vo.UserID, userAgentID vo.UserAgentID) (*common.UserAgentResult, error)
	BatchFind(ctx context.Context, userID vo.UserID, userAgentIDs []vo.UserAgentID) (map[vo.UserAgentID]common.UserAgentResult, error)
	BatchFindByAgentIDs(ctx context.Context, userID vo.UserID, agentIDs []vo.AgentID) (map[vo.AgentID]common.UserAgentResult, error)
	List(ctx context.Context, userID vo.UserID, pageSize int32, pageToken string) ([]common.UserAgentResult, string, error)
}
