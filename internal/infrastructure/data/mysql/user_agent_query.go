package mysql

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/application/query"
	"github.com/velonyapp/ai/internal/domain/vo"
)

var _ query.UserAgent = (*userAgentQuery)(nil)

type userAgentQuery struct {
	db  *sql.DB
	log *slog.Logger
}

func NewUserAgentQuery(
	db *sql.DB,
	log *slog.Logger,
) query.UserAgent {
	return &userAgentQuery{
		db:  db,
		log: log,
	}
}

type queryUserAgentScanner interface {
	Scan(dest ...any) error
}

func (q *userAgentQuery) Find(ctx context.Context, userID vo.UserID, userAgentID vo.UserAgentID, scope query.UserAgentScope) (*common.UserAgentResult, error) {
	var row *sql.Row
	if scope.UserID.Equal(userID) {
		const query = `
			SELECT
				id,
				user_id,
				agent_id,
				create_time,
				update_time
			FROM user_agents
			WHERE id = ?
				AND user_id = ?
			LIMIT 1
		`

		row = executor(ctx, q.db).QueryRowContext(ctx, query,
			userAgentID.String(),
			userID.String(),
		)
	} else {
		const query = `
			SELECT
				ua.id,
				ua.user_id,
				ua.agent_id,
				ua.create_time,
				ua.update_time
			FROM user_agents ua
			INNER JOIN agents a ON a.id = ua.agent_id
			WHERE ua.id = ?
				AND ua.user_id = ?
				AND (a.visibility = ? OR a.user_id = ?)
			LIMIT 1
		`

		row = executor(ctx, q.db).QueryRowContext(ctx, query,
			userAgentID.String(),
			userID.String(),
			visibilityPublic,
			scope.UserID.String(),
		)
	}

	userAgent, err := scanQueryUserAgent(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		q.log.ErrorContext(ctx,
			"failed to find user agent",
			slog.String("user_agent_id", userAgentID.String()),
			slog.String("user_id", userID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}

	return &userAgent, nil
}

func (q *userAgentQuery) BatchFind(ctx context.Context, userID vo.UserID, userAgentIDs []vo.UserAgentID, scope query.UserAgentScope) (map[vo.UserAgentID]common.UserAgentResult, error) {
	results := make(map[vo.UserAgentID]common.UserAgentResult, len(userAgentIDs))
	if len(userAgentIDs) == 0 {
		return results, nil
	}

	placeholders := make([]string, len(userAgentIDs))
	args := make([]any, 0, len(userAgentIDs)+3)

	for i, userAgentID := range userAgentIDs {
		placeholders[i] = "?"
		args = append(args, userAgentID.String())
	}

	var query string
	if scope.UserID.Equal(userID) {
		args = append(args, userID.String())
		query = `
			SELECT
				id,
				user_id,
				agent_id,
				create_time,
				update_time
			FROM user_agents
			WHERE id IN (` + strings.Join(placeholders, ", ") + `)
				AND user_id = ?
		`
	} else {
		args = append(args, userID.String(), visibilityPublic, scope.UserID.String())
		query = `
			SELECT
				ua.id,
				ua.user_id,
				ua.agent_id,
				ua.create_time,
				ua.update_time
			FROM user_agents ua
			INNER JOIN agents a ON a.id = ua.agent_id
			WHERE ua.id IN (` + strings.Join(placeholders, ", ") + `)
				AND ua.user_id = ?
				AND (a.visibility = ? OR a.user_id = ?)
		`
	}

	rows, err := executor(ctx, q.db).QueryContext(ctx, query, args...)
	if err != nil {
		q.log.ErrorContext(ctx,
			"failed to batch find user agents",
			slog.Int("user_agent_count", len(userAgentIDs)),
			slog.String("user_id", userID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}
	defer rows.Close()

	userAgents := make(map[string]common.UserAgentResult, len(userAgentIDs))
	for rows.Next() {
		userAgent, err := scanQueryUserAgent(rows)
		if err != nil {
			q.log.ErrorContext(ctx,
				"failed to scan user agent during batch find",
				slog.Any("error", err),
			)
			return nil, err
		}

		userAgents[userAgent.ID] = userAgent
	}

	if err := rows.Err(); err != nil {
		q.log.ErrorContext(ctx,
			"failed to iterate user agents during batch find",
			slog.Any("error", err),
		)
		return nil, err
	}

	for _, userAgentID := range userAgentIDs {
		if userAgent, ok := userAgents[userAgentID.String()]; ok {
			results[userAgentID] = userAgent
		}
	}

	return results, nil
}

func (q *userAgentQuery) BatchFindByAgentIDs(ctx context.Context, userID vo.UserID, agentIDs []vo.AgentID, scope query.UserAgentScope) (map[vo.AgentID]common.UserAgentResult, error) {
	results := make(map[vo.AgentID]common.UserAgentResult, len(agentIDs))
	if len(agentIDs) == 0 {
		return results, nil
	}

	placeholders := make([]string, len(agentIDs))
	args := make([]any, 0, len(agentIDs)+3)
	args = append(args, userID.String())

	for i, agentID := range agentIDs {
		placeholders[i] = "?"
		args = append(args, agentID.String())
	}

	var query string
	if scope.UserID.Equal(userID) {
		query = `
			SELECT
				id,
				user_id,
				agent_id,
				create_time,
				update_time
			FROM user_agents
			WHERE user_id = ?
				AND agent_id IN (` + strings.Join(placeholders, ", ") + `)
		`
	} else {
		args = append(args, visibilityPublic, scope.UserID.String())
		query = `
			SELECT
				ua.id,
				ua.user_id,
				ua.agent_id,
				ua.create_time,
				ua.update_time
			FROM user_agents ua
			INNER JOIN agents a ON a.id = ua.agent_id
			WHERE ua.user_id = ?
				AND ua.agent_id IN (` + strings.Join(placeholders, ", ") + `)
				AND (a.visibility = ? OR a.user_id = ?)
		`
	}

	rows, err := executor(ctx, q.db).QueryContext(ctx, query, args...)
	if err != nil {
		q.log.ErrorContext(ctx,
			"failed to batch find user agents by agent ids",
			slog.Int("agent_count", len(agentIDs)),
			slog.String("user_id", userID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}
	defer rows.Close()

	userAgents := make(map[string]common.UserAgentResult, len(agentIDs))
	for rows.Next() {
		userAgent, err := scanQueryUserAgent(rows)
		if err != nil {
			q.log.ErrorContext(ctx,
				"failed to scan user agent during batch find by agent ids",
				slog.Any("error", err),
			)
			return nil, err
		}

		userAgents[userAgent.AgentID] = userAgent
	}

	if err := rows.Err(); err != nil {
		q.log.ErrorContext(ctx,
			"failed to iterate user agents during batch find by agent ids",
			slog.Any("error", err),
		)
		return nil, err
	}

	for _, agentID := range agentIDs {
		if userAgent, ok := userAgents[agentID.String()]; ok {
			results[agentID] = userAgent
		}
	}

	return results, nil
}

type userAgentCursor struct {
	ActorID string    `json:"actor_id"`
	UserID  string    `json:"user_id"`
	Time    time.Time `json:"time"`
	ID      string    `json:"id"`
}

func (q *userAgentQuery) List(ctx context.Context, userID vo.UserID, scope query.UserAgentScope, pageSize int32, pageToken string) ([]common.UserAgentResult, string, error) {
	var (
		rows *sql.Rows
		err  error
	)
	if pageToken == "" {
		if scope.UserID.Equal(userID) {
			const query = `
				SELECT
					id,
					user_id,
					agent_id,
					create_time,
					update_time
				FROM user_agents
				WHERE user_id = ?
				ORDER BY
					create_time DESC,
					id DESC
				LIMIT ?
			`

			rows, err = executor(ctx, q.db).QueryContext(ctx, query,
				userID.String(),
				int64(pageSize)+1,
			)
		} else {
			const query = `
				SELECT
					ua.id,
					ua.user_id,
					ua.agent_id,
					ua.create_time,
					ua.update_time
				FROM user_agents ua
				INNER JOIN agents a ON a.id = ua.agent_id
				WHERE ua.user_id = ?
					AND (a.visibility = ? OR a.user_id = ?)
				ORDER BY
					ua.create_time DESC,
					ua.id DESC
				LIMIT ?
			`

			rows, err = executor(ctx, q.db).QueryContext(ctx, query,
				userID.String(),
				visibilityPublic,
				scope.UserID.String(),
				int64(pageSize)+1,
			)
		}
	} else {
		data, decodeErr := base64.RawURLEncoding.DecodeString(pageToken)
		if decodeErr != nil {
			return nil, "", common.ErrInvalidPageToken
		}

		var cursor userAgentCursor
		if unmarshalErr := json.Unmarshal(data, &cursor); unmarshalErr != nil ||
			cursor.ActorID != scope.UserID.String() ||
			cursor.UserID != userID.String() ||
			cursor.Time.IsZero() ||
			cursor.ID == "" {
			return nil, "", common.ErrInvalidPageToken
		}

		if scope.UserID.Equal(userID) {
			const query = `
				SELECT
					id,
					user_id,
					agent_id,
					create_time,
					update_time
				FROM user_agents
				WHERE user_id = ?
					AND (create_time, id) < (?, ?)
				ORDER BY
					create_time DESC,
					id DESC
				LIMIT ?
			`

			rows, err = executor(ctx, q.db).QueryContext(ctx, query,
				userID.String(),
				cursor.Time,
				cursor.ID,
				int64(pageSize)+1,
			)
		} else {
			const query = `
				SELECT
					ua.id,
					ua.user_id,
					ua.agent_id,
					ua.create_time,
					ua.update_time
				FROM user_agents ua
				INNER JOIN agents a ON a.id = ua.agent_id
				WHERE ua.user_id = ?
					AND (a.visibility = ? OR a.user_id = ?)
					AND (ua.create_time, ua.id) < (?, ?)
				ORDER BY
					ua.create_time DESC,
					ua.id DESC
				LIMIT ?
			`

			rows, err = executor(ctx, q.db).QueryContext(ctx, query,
				userID.String(),
				visibilityPublic,
				scope.UserID.String(),
				cursor.Time,
				cursor.ID,
				int64(pageSize)+1,
			)
		}
	}
	if err != nil {
		q.log.ErrorContext(ctx,
			"failed to list user agents",
			slog.String("user_id", userID.String()),
			slog.Int("page_size", int(pageSize)),
			slog.Any("error", err),
		)
		return nil, "", err
	}
	defer rows.Close()

	userAgents := make([]common.UserAgentResult, 0, pageSize)
	for rows.Next() {
		if len(userAgents) == int(pageSize) {
			nextCursor := userAgentCursor{
				ActorID: scope.UserID.String(),
				UserID:  userID.String(),
				Time:    userAgents[len(userAgents)-1].CreateTime,
				ID:      userAgents[len(userAgents)-1].ID,
			}

			data, err := json.Marshal(nextCursor)
			if err != nil {
				q.log.ErrorContext(ctx,
					"failed to marshal user agent page token",
					slog.String("user_id", userID.String()),
					slog.Any("error", err),
				)
				return nil, "", err
			}

			return userAgents, base64.RawURLEncoding.EncodeToString(data), nil
		}

		userAgent, err := scanQueryUserAgent(rows)
		if err != nil {
			q.log.ErrorContext(ctx,
				"failed to scan user agent during list",
				slog.Any("error", err),
			)
			return nil, "", err
		}

		userAgents = append(userAgents, userAgent)
	}
	if err := rows.Err(); err != nil {
		q.log.ErrorContext(ctx,
			"failed to iterate user agents during list",
			slog.Any("error", err),
		)
		return nil, "", err
	}

	return userAgents, "", nil
}

func scanQueryUserAgent(scanner queryUserAgentScanner) (common.UserAgentResult, error) {
	var (
		id         string
		userID     string
		agentID    string
		createTime time.Time
		updateTime time.Time
	)

	if err := scanner.Scan(
		&id,
		&userID,
		&agentID,
		&createTime,
		&updateTime,
	); err != nil {
		return common.UserAgentResult{}, err
	}

	return common.UserAgentResult{
		ID:         id,
		UserID:     userID,
		AgentID:    agentID,
		CreateTime: createTime,
		UpdateTime: updateTime,
	}, nil
}
