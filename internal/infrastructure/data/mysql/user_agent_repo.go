package mysql

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/velonyapp/ai/internal/application/domainevent"
	"github.com/velonyapp/ai/internal/domain/entity"
	"github.com/velonyapp/ai/internal/domain/repo"
	"github.com/velonyapp/ai/internal/domain/vo"
)

var _ repo.UserAgent = (*userAgentRepo)(nil)

type userAgentRepo struct {
	db         *sql.DB
	dispatcher *domainevent.Dispatcher
	log        *slog.Logger
}

func NewUserAgentRepo(
	db *sql.DB,
	dispatcher *domainevent.Dispatcher,
	log *slog.Logger,
) repo.UserAgent {
	return &userAgentRepo{
		db:         db,
		dispatcher: dispatcher,
		log:        log,
	}
}

type repoUserAgentScanner interface {
	Scan(dest ...any) error
}

func (r *userAgentRepo) FindByID(ctx context.Context, userAgentID vo.UserAgentID) (*entity.UserAgent, error) {
	const query = `
		SELECT
			id,
			user_id,
			agent_id,
			create_time,
			update_time,
			version
		FROM user_agents
		WHERE id = ?
		LIMIT 1
	`

	row := executor(ctx, r.db).QueryRowContext(ctx, query, userAgentID.String())

	userAgent, err := scanRepoUserAgent(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		r.log.ErrorContext(ctx,
			"failed to find user agent",
			slog.String("user_agent_id", userAgentID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}

	return userAgent, nil
}

func (r *userAgentRepo) FindByUserIDAndAgentID(ctx context.Context, userID vo.UserID, agentID vo.AgentID) (*entity.UserAgent, error) {
	const query = `
		SELECT
			id,
			user_id,
			agent_id,
			create_time,
			update_time,
			version
		FROM user_agents
		WHERE user_id = ?
			AND agent_id = ?
		LIMIT 1
	`

	row := executor(ctx, r.db).QueryRowContext(ctx, query, userID.String(), agentID.String())

	userAgent, err := scanRepoUserAgent(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		r.log.ErrorContext(ctx,
			"failed to find user agent by user ID and agent ID",
			slog.String("user_id", userID.String()),
			slog.String("agent_id", agentID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}

	return userAgent, nil
}

func (r *userAgentRepo) Save(ctx context.Context, userAgent *entity.UserAgent) error {
	if !userAgent.IsDirty() {
		return nil
	}

	if userAgent.IsRemoved() {
		if !userAgent.IsNew() {
			const query = `
				DELETE FROM user_agents
				WHERE id = ?
			`

			_, err := executor(ctx, r.db).ExecContext(ctx, query, userAgent.ID().String())
			if err != nil {
				r.log.ErrorContext(ctx,
					"failed to delete user agent",
					slog.String("user_agent_id", userAgent.ID().String()),
					slog.Any("error", err),
				)
				return err
			}
		}
	} else {
		if userAgent.IsNew() {
			const query = `
				INSERT INTO user_agents (
					id,
					user_id,
					agent_id,
					create_time,
					update_time,
					version
				)
				VALUES (?, ?, ?, ?, ?, ?)
			`

			if _, err := executor(ctx, r.db).ExecContext(ctx, query,
				userAgent.ID().String(),
				userAgent.UserID().String(),
				userAgent.AgentID().String(),
				userAgent.CreateTime(),
				userAgent.UpdateTime(),
				userAgent.Version(),
			); err != nil {
				var mysqlErr *mysql.MySQLError
				if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
					return repo.ErrUserAgentAlreadyExists
				}

				r.log.ErrorContext(ctx,
					"failed to insert user agent",
					slog.String("user_agent_id", userAgent.ID().String()),
					slog.Any("error", err),
				)
				return err
			}
		} else {
			const query = `
				UPDATE user_agents
				SET
					update_time = ?,
					version = ?
				WHERE id = ?
					AND version = ?
			`

			result, err := executor(ctx, r.db).ExecContext(ctx, query,
				userAgent.UpdateTime(),
				userAgent.Version(),
				userAgent.ID().String(),
				userAgent.Version()-1,
			)
			if err != nil {
				r.log.ErrorContext(ctx,
					"failed to update user agent",
					slog.String("user_agent_id", userAgent.ID().String()),
					slog.Any("error", err),
				)
				return err
			}
			rowsAffected, err := result.RowsAffected()
			if err != nil {
				r.log.ErrorContext(ctx,
					"failed to get user agent rows affected",
					slog.String("user_agent_id", userAgent.ID().String()),
					slog.Any("error", err),
				)
				return err
			}
			if rowsAffected == 0 {
				return repo.ErrUserAgentVersionConflict
			}
		}
	}

	for _, domainEvent := range userAgent.PullEvents() {
		if err := r.dispatcher.Dispatch(ctx, domainEvent); err != nil {
			r.log.ErrorContext(ctx,
				"failed to dispatch user agent domain event",
				slog.String("user_agent_id", userAgent.ID().String()),
				slog.Any("error", err),
			)
			return err
		}
	}

	userAgent.MarkPersisted()

	return nil
}

func scanRepoUserAgent(scanner repoUserAgentScanner) (*entity.UserAgent, error) {
	var (
		idRaw      string
		userIDRaw  string
		agentIDRaw string
		createTime time.Time
		updateTime time.Time
		version    uint32
	)

	if err := scanner.Scan(
		&idRaw,
		&userIDRaw,
		&agentIDRaw,
		&createTime,
		&updateTime,
		&version,
	); err != nil {
		return nil, err
	}

	id, _ := vo.NewUserAgentID(idRaw)
	userID := vo.NewUserID(userIDRaw)
	agentID, _ := vo.NewAgentID(agentIDRaw)

	return entity.ReconstituteUserAgent(
		id,
		userID,
		agentID,
		createTime,
		updateTime,
		nil,
		version,
	), nil
}
