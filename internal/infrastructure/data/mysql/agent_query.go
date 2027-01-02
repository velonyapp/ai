package mysql

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/application/query"
	"github.com/velonyapp/ai/internal/domain/vo"
)

var _ query.Agent = (*agentQuery)(nil)

type agentQuery struct {
	db  *sql.DB
	log *slog.Logger
}

func NewAgentQuery(
	db *sql.DB,
	log *slog.Logger,
) query.Agent {
	return &agentQuery{
		db:  db,
		log: log,
	}
}

type queryAgentScanner interface {
	Scan(dest ...any) error
}

func (q *agentQuery) Find(ctx context.Context, agentID vo.AgentID, scope query.AgentScope) (*common.AgentResult, error) {
	const query = `
		SELECT
			id,
			user_id,
			alias,
			description,
			internal_system_prompt,
			external_system_prompt,
			visibility,
			create_time,
			update_time
		FROM agents
		WHERE id = ?
			AND (visibility = ? OR user_id = ?)
		LIMIT 1
	`

	row := executor(ctx, q.db).QueryRowContext(ctx, query,
		agentID.String(),
		visibilityPublic,
		scope.UserID.String(),
	)

	agent, err := scanQueryAgent(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		q.log.ErrorContext(ctx,
			"failed to find agent",
			slog.String("agent_id", agentID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}

	return &agent, nil
}

func (q *agentQuery) BatchFind(ctx context.Context, agentIDs []vo.AgentID, scope query.AgentScope) (map[vo.AgentID]common.AgentResult, error) {
	results := make(map[vo.AgentID]common.AgentResult, len(agentIDs))
	if len(agentIDs) == 0 {
		return results, nil
	}

	placeholders := make([]string, len(agentIDs))
	args := make([]any, 0, len(agentIDs)+2)

	for i, agentID := range agentIDs {
		placeholders[i] = "?"
		args = append(args, agentID.String())
	}

	args = append(args, visibilityPublic, scope.UserID.String())

	query := `
		SELECT
			id,
			user_id,
			alias,
			description,
			internal_system_prompt,
			external_system_prompt,
			visibility,
			create_time,
			update_time
		FROM agents
		WHERE id IN (` + strings.Join(placeholders, ", ") + `)
			AND (visibility = ? OR user_id = ?)
	`

	rows, err := executor(ctx, q.db).QueryContext(ctx, query, args...)
	if err != nil {
		q.log.ErrorContext(ctx,
			"failed to batch find agents",
			slog.Int("agent_count", len(agentIDs)),
			slog.Any("error", err),
		)
		return nil, err
	}
	defer rows.Close()

	agents := make(map[string]common.AgentResult, len(agentIDs))
	for rows.Next() {
		agent, err := scanQueryAgent(rows)
		if err != nil {
			q.log.ErrorContext(ctx,
				"failed to scan agent during batch find",
				slog.Any("error", err),
			)
			return nil, err
		}

		agents[agent.ID] = agent
	}

	if err := rows.Err(); err != nil {
		q.log.ErrorContext(ctx,
			"failed to iterate agents during batch find",
			slog.Any("error", err),
		)
		return nil, err
	}

	for _, agentID := range agentIDs {
		if agent, ok := agents[agentID.String()]; ok {
			results[agentID] = agent
		}
	}

	return results, nil
}

func scanQueryAgent(scanner queryAgentScanner) (common.AgentResult, error) {
	var (
		id                   string
		userID               string
		alias                string
		description          string
		internalSystemPrompt string
		externalSystemPrompt string
		visibilityRaw        uint8
		createTime           time.Time
		updateTime           time.Time
	)

	if err := scanner.Scan(
		&id,
		&userID,
		&alias,
		&description,
		&internalSystemPrompt,
		&externalSystemPrompt,
		&visibilityRaw,
		&createTime,
		&updateTime,
	); err != nil {
		return common.AgentResult{}, err
	}

	return common.AgentResult{
		ID:                   id,
		UserID:               userID,
		Alias:                alias,
		Description:          description,
		InternalSystemPrompt: internalSystemPrompt,
		ExternalSystemPrompt: externalSystemPrompt,
		Visibility:           parseVisibility(visibilityRaw),
		CreateTime:           createTime,
		UpdateTime:           updateTime,
	}, nil
}
