package repo

import (
	"context"
	"errors"

	"github.com/velonyapp/ai/internal/domain/entity"
	"github.com/velonyapp/ai/internal/domain/vo"
)

var (
	ErrUserModelAlreadyExists   = errors.New("user model already exists")
	ErrUserModelVersionConflict = errors.New("user model version conflict")
)

type UserModel interface {
	FindByID(ctx context.Context, userModelID vo.UserModelID) (*entity.UserModel, error)
	FindByUserIDAndModelID(ctx context.Context, userID vo.UserID, modelID vo.ModelID) (*entity.UserModel, error)

	Save(ctx context.Context, userModel *entity.UserModel) error
}
