package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type UserModelFilter struct {
	ModelID *vo.ModelID
}

type UserModel interface {
	Find(ctx context.Context, userID vo.UserID, userModelID vo.UserModelID) (*common.UserModelResult, error)
	BatchFind(ctx context.Context, userID vo.UserID, userModelIDs []vo.UserModelID) (map[vo.UserModelID]common.UserModelResult, error)
	List(ctx context.Context, userID vo.UserID, filter UserModelFilter, pageSize int32, pageToken string) ([]common.UserModelResult, string, error)
}
