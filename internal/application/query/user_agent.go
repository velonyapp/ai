package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type UserAgentFilter struct {
	AgentID *vo.AgentID
}

type UserAgent interface {
	Find(ctx context.Context, userID vo.UserID, userAgentID vo.UserAgentID) (*common.UserAgentResult, error)
	BatchFind(ctx context.Context, userID vo.UserID, userAgentIDs []vo.UserAgentID) (map[vo.UserAgentID]common.UserAgentResult, error)
	List(ctx context.Context, userID vo.UserID, filter UserAgentFilter, pageSize int32, pageToken string) ([]common.UserAgentResult, string, error)
}
