package repo

import (
	"context"
	"errors"

	"github.com/velonyapp/ai/internal/domain/entity"
	"github.com/velonyapp/ai/internal/domain/vo"
)

var (
	ErrUserAgentAlreadyExists   = errors.New("user agent already exists")
	ErrUserAgentVersionConflict = errors.New("user agent version conflict")
)

type UserAgent interface {
	FindByID(ctx context.Context, userAgentID vo.UserAgentID) (*entity.UserAgent, error)
	FindByUserIDAndAgentID(ctx context.Context, userID vo.UserID, agentID vo.AgentID) (*entity.UserAgent, error)

	Save(ctx context.Context, userAgent *entity.UserAgent) error
}
