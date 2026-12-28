package repo

import (
	"context"
	"errors"

	"github.com/velonyapp/ai/internal/domain/entity"
	"github.com/velonyapp/ai/internal/domain/vo"
)

var (
	ErrAgentVersionConflict = errors.New("agent version conflict")
)

type Agent interface {
	FindByID(ctx context.Context, agentID vo.AgentID) (*entity.Agent, error)

	Save(ctx context.Context, agent *entity.Agent) error
}
