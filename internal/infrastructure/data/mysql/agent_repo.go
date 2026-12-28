package mysql

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"

	"github.com/velonyapp/ai/internal/application/domainevent"
	"github.com/velonyapp/ai/internal/domain/entity"
	"github.com/velonyapp/ai/internal/domain/repo"
	"github.com/velonyapp/ai/internal/domain/vo"
)

var _ repo.Agent = (*agentRepo)(nil)

type agentRepo struct {
	db         *sql.DB
	dispatcher *domainevent.Dispatcher
	log        *slog.Logger
}

func NewAgentRepo(
	db *sql.DB,
	dispatcher *domainevent.Dispatcher,
	log *slog.Logger,
) repo.Agent {
	return &agentRepo{
		db:         db,
		dispatcher: dispatcher,
		log:        log,
	}
}

type repoAgentScanner interface {
	Scan(dest ...any) error
}

func (r *agentRepo) FindByID(ctx context.Context, agentID vo.AgentID) (*entity.Agent, error) {
	const query = `
		SELECT
			id,
			user_id,
			alias,
			description,
			internal_system_prompt,
			internal_system_prompt_visibility,
			external_system_prompt,
			external_system_prompt_visibility,
			create_time,
			update_time,
			version
		FROM agents
		WHERE id = ?
		LIMIT 1
	`

	row := executor(ctx, r.db).QueryRowContext(ctx, query, agentID.String())

	agent, err := scanRepoAgent(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		r.log.ErrorContext(ctx,
			"failed to find agent",
			slog.String("agent_id", agentID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}

	return agent, nil
}

func (r *agentRepo) Save(ctx context.Context, agent *entity.Agent) error {
	if !agent.IsDirty() {
		return nil
	}

	if agent.IsDeleted() {
		if !agent.IsNew() {
			const query = `
				DELETE FROM agents
				WHERE id = ?
			`

			_, err := executor(ctx, r.db).ExecContext(ctx, query, agent.ID().String())
			if err != nil {
				r.log.ErrorContext(ctx,
					"failed to delete agent",
					slog.String("agent_id", agent.ID().String()),
					slog.Any("error", err),
				)
				return err
			}
		}
	} else {
		if agent.IsNew() {
			const query = `
				INSERT INTO agents (
					id,
					user_id,
					alias,
					description,
					internal_system_prompt,
					internal_system_prompt_visibility,
					external_system_prompt,
					external_system_prompt_visibility,
					create_time,
					update_time,
					version
				)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			`

			if _, err := executor(ctx, r.db).ExecContext(ctx, query,
				agent.ID().String(),
				agent.UserID().String(),
				agent.Alias().String(),
				agent.Description().String(),
				agent.InternalSystemPrompt().String(),
				formatAgentPromptVisibility(agent.InternalSystemPromptVisibility().String()),
				agent.ExternalSystemPrompt().String(),
				formatAgentPromptVisibility(agent.ExternalSystemPromptVisibility().String()),
				agent.CreateTime(),
				agent.UpdateTime(),
				agent.Version(),
			); err != nil {
				r.log.ErrorContext(ctx,
					"failed to insert agent",
					slog.String("agent_id", agent.ID().String()),
					slog.Any("error", err),
				)
				return err
			}
		} else {
			const query = `
				UPDATE agents
				SET
					alias = ?,
					description = ?,
					internal_system_prompt = ?,
					internal_system_prompt_visibility = ?,
					external_system_prompt = ?,
					external_system_prompt_visibility = ?,
					update_time = ?,
					version = ?
				WHERE id = ?
					AND version = ?
			`

			result, err := executor(ctx, r.db).ExecContext(ctx, query,
				agent.Alias().String(),
				agent.Description().String(),
				agent.InternalSystemPrompt().String(),
				formatAgentPromptVisibility(agent.InternalSystemPromptVisibility().String()),
				agent.ExternalSystemPrompt().String(),
				formatAgentPromptVisibility(agent.ExternalSystemPromptVisibility().String()),
				agent.UpdateTime(),
				agent.Version(),
				agent.ID().String(),
				agent.Version()-1,
			)
			if err != nil {
				r.log.ErrorContext(ctx,
					"failed to update agent",
					slog.String("agent_id", agent.ID().String()),
					slog.Any("error", err),
				)
				return err
			}
			rowsAffected, err := result.RowsAffected()
			if err != nil {
				r.log.ErrorContext(ctx,
					"failed to get agent rows affected",
					slog.String("agent_id", agent.ID().String()),
					slog.Any("error", err),
				)
				return err
			}
			if rowsAffected == 0 {
				return repo.ErrAgentVersionConflict
			}
		}
	}

	for _, domainEvent := range agent.PullEvents() {
		if err := r.dispatcher.Dispatch(ctx, domainEvent); err != nil {
			r.log.ErrorContext(ctx,
				"failed to dispatch agent domain event",
				slog.String("agent_id", agent.ID().String()),
				slog.Any("error", err),
			)
			return err
		}
	}

	agent.MarkPersisted()

	return nil
}

func scanRepoAgent(scanner repoAgentScanner) (*entity.Agent, error) {
	var (
		idRaw                             string
		userIDRaw                         string
		aliasRaw                          string
		descriptionRaw                    string
		internalSystemPromptRaw           string
		internalSystemPromptVisibilityRaw uint8
		externalSystemPromptRaw           string
		externalSystemPromptVisibilityRaw uint8
		createTime                        time.Time
		updateTime                        time.Time
		version                           uint32
	)

	if err := scanner.Scan(
		&idRaw,
		&userIDRaw,
		&aliasRaw,
		&descriptionRaw,
		&internalSystemPromptRaw,
		&internalSystemPromptVisibilityRaw,
		&externalSystemPromptRaw,
		&externalSystemPromptVisibilityRaw,
		&createTime,
		&updateTime,
		&version,
	); err != nil {
		return nil, err
	}

	id, _ := vo.NewAgentID(idRaw)
	userID := vo.NewUserID(userIDRaw)
	alias, _ := vo.NewAgentAlias(aliasRaw)
	description, _ := vo.NewAgentDescription(descriptionRaw)
	internalSystemPrompt, _ := vo.NewAgentInternalSystemPrompt(internalSystemPromptRaw)
	internalSystemPromptVisibility, _ := vo.NewAgentPromptVisibility(parseAgentPromptVisibility(internalSystemPromptVisibilityRaw))
	externalSystemPrompt, _ := vo.NewAgentExternalSystemPrompt(externalSystemPromptRaw)
	externalSystemPromptVisibility, _ := vo.NewAgentPromptVisibility(parseAgentPromptVisibility(externalSystemPromptVisibilityRaw))

	return entity.ReconstituteAgent(
		id,
		userID,
		alias,
		description,
		internalSystemPrompt,
		internalSystemPromptVisibility,
		externalSystemPrompt,
		externalSystemPromptVisibility,
		createTime,
		updateTime,
		nil,
		version,
	), nil
}
