package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type UserModelScope struct {
	UserID vo.UserID
}

type UserModel interface {
	Find(ctx context.Context, userID vo.UserID, userModelID vo.UserModelID, scope UserModelScope) (*common.UserModelResult, error)
	BatchFind(ctx context.Context, userID vo.UserID, userModelIDs []vo.UserModelID, scope UserModelScope) (map[vo.UserModelID]common.UserModelResult, error)
	BatchFindByModelIDs(ctx context.Context, userID vo.UserID, modelIDs []vo.ModelID, scope UserModelScope) (map[vo.ModelID]common.UserModelResult, error)
	List(ctx context.Context, userID vo.UserID, scope UserModelScope, pageSize int32, pageToken string) ([]common.UserModelResult, string, error)
}
