package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type Model interface {
	Find(ctx context.Context, modelID vo.ModelID) (*common.ModelResult, error)
	BatchFind(ctx context.Context, modelIDs []vo.ModelID) (map[vo.ModelID]common.ModelResult, error)
}
