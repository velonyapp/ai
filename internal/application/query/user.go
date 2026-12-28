package query

import (
	"context"

	"github.com/velonyapp/ai/internal/domain/vo"
)

type User interface {
	Exists(ctx context.Context, userID vo.UserID) (bool, error)
}
