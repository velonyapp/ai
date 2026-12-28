package repo

import (
	"context"
	"errors"

	"github.com/velonyapp/ai/internal/domain/entity"
	"github.com/velonyapp/ai/internal/domain/vo"
)

var (
	ErrModelVersionConflict = errors.New("model version conflict")
)

type Model interface {
	FindByID(ctx context.Context, modelID vo.ModelID) (*entity.Model, error)

	Save(ctx context.Context, model *entity.Model) error
}
