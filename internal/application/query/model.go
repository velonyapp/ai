package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type ModelScope struct {
	UserID vo.UserID
}

type Model interface {
	Find(ctx context.Context, modelID vo.ModelID, scope ModelScope) (*common.ModelResult, error)
	BatchFind(ctx context.Context, modelIDs []vo.ModelID, scope ModelScope) (map[vo.ModelID]common.ModelResult, error)
}
