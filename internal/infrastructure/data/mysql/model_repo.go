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

var _ repo.Model = (*modelRepo)(nil)

type modelRepo struct {
	db         *sql.DB
	dispatcher *domainevent.Dispatcher
	log        *slog.Logger
}

func NewModelRepo(
	db *sql.DB,
	dispatcher *domainevent.Dispatcher,
	log *slog.Logger,
) repo.Model {
	return &modelRepo{
		db:         db,
		dispatcher: dispatcher,
		log:        log,
	}
}

type repoModelScanner interface {
	Scan(dest ...any) error
}

func (r *modelRepo) FindByID(ctx context.Context, modelID vo.ModelID) (*entity.Model, error) {
	const query = `
		SELECT
			id,
			user_id,
			display_name,
			description,
			provider,
			base_url,
			base_model,
			api_key,
			visibility,
			create_time,
			update_time,
			version
		FROM models
		WHERE id = ?
		LIMIT 1
	`

	row := executor(ctx, r.db).QueryRowContext(ctx, query, modelID.String())

	model, err := scanRepoModel(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		r.log.ErrorContext(ctx,
			"failed to find model",
			slog.String("model_id", modelID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}

	return model, nil
}

func (r *modelRepo) Save(ctx context.Context, model *entity.Model) error {
	if !model.IsDirty() {
		return nil
	}

	var apiKeyRaw any
	if apiKey := model.APIKey(); apiKey != nil {
		apiKeyRaw = apiKey.Bytes()
	}

	if model.IsDeleted() {
		if !model.IsNew() {
			const query = `
				DELETE FROM models
				WHERE id = ?
			`

			_, err := executor(ctx, r.db).ExecContext(ctx, query, model.ID().String())
			if err != nil {
				r.log.ErrorContext(ctx,
					"failed to delete model",
					slog.String("model_id", model.ID().String()),
					slog.Any("error", err),
				)
				return err
			}
		}
	} else {
		if model.IsNew() {
			const query = `
				INSERT INTO models (
					id,
					user_id,
					display_name,
					description,
					provider,
					base_url,
					base_model,
					api_key,
					visibility,
					create_time,
					update_time,
					version
				)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			`

			if _, err := executor(ctx, r.db).ExecContext(ctx, query,
				model.ID().String(),
				model.UserID().String(),
				model.DisplayName().String(),
				model.Description().String(),
				formatModelProvider(model.Provider().String()),
				model.BaseURL().String(),
				model.BaseModel().String(),
				apiKeyRaw,
				formatVisibility(model.Visibility().String()),
				model.CreateTime(),
				model.UpdateTime(),
				model.Version(),
			); err != nil {
				r.log.ErrorContext(ctx,
					"failed to insert model",
					slog.String("model_id", model.ID().String()),
					slog.Any("error", err),
				)
				return err
			}
		} else {
			const query = `
				UPDATE models
				SET
					display_name = ?,
					description = ?,
					provider = ?,
					base_url = ?,
					base_model = ?,
					api_key = ?,
					visibility = ?,
					update_time = ?,
					version = ?
				WHERE id = ?
					AND version = ?
			`

			result, err := executor(ctx, r.db).ExecContext(ctx, query,
				model.DisplayName().String(),
				model.Description().String(),
				formatModelProvider(model.Provider().String()),
				model.BaseURL().String(),
				model.BaseModel().String(),
				apiKeyRaw,
				formatVisibility(model.Visibility().String()),
				model.UpdateTime(),
				model.Version(),
				model.ID().String(),
				model.Version()-1,
			)
			if err != nil {
				r.log.ErrorContext(ctx,
					"failed to update model",
					slog.String("model_id", model.ID().String()),
					slog.Any("error", err),
				)
				return err
			}
			rowsAffected, err := result.RowsAffected()
			if err != nil {
				r.log.ErrorContext(ctx,
					"failed to get model rows affected",
					slog.String("model_id", model.ID().String()),
					slog.Any("error", err),
				)
				return err
			}
			if rowsAffected == 0 {
				return repo.ErrModelVersionConflict
			}
		}
	}

	for _, domainEvent := range model.PullEvents() {
		if err := r.dispatcher.Dispatch(ctx, domainEvent); err != nil {
			r.log.ErrorContext(ctx,
				"failed to dispatch model domain event",
				slog.String("model_id", model.ID().String()),
				slog.Any("error", err),
			)
			return err
		}
	}

	model.MarkPersisted()

	return nil
}

func scanRepoModel(scanner repoModelScanner) (*entity.Model, error) {
	var (
		idRaw          string
		userIDRaw      string
		displayNameRaw string
		descriptionRaw string
		providerRaw    uint8
		baseURLRaw     string
		baseModelRaw   string
		apiKeyRaw      []byte
		visibilityRaw  uint8
		createTime     time.Time
		updateTime     time.Time
		version        uint32
	)

	if err := scanner.Scan(
		&idRaw,
		&userIDRaw,
		&displayNameRaw,
		&descriptionRaw,
		&providerRaw,
		&baseURLRaw,
		&baseModelRaw,
		&apiKeyRaw,
		&visibilityRaw,
		&createTime,
		&updateTime,
		&version,
	); err != nil {
		return nil, err
	}

	id, _ := vo.NewModelID(idRaw)
	userID := vo.NewUserID(userIDRaw)
	displayName, _ := vo.NewDisplayName(displayNameRaw)
	description, _ := vo.NewDescription(descriptionRaw)
	provider, _ := vo.NewProvider(parseModelProvider(providerRaw))
	baseURL, _ := vo.NewBaseURL(baseURLRaw)
	baseModel, _ := vo.NewBaseModel(baseModelRaw)
	visibility, _ := vo.NewVisibility(parseVisibility(visibilityRaw))

	var apiKey *vo.EncryptedAPIKey
	if len(apiKeyRaw) > 0 {
		value, _ := vo.NewEncryptedAPIKey(apiKeyRaw)
		apiKey = &value
	}

	return entity.ReconstituteModel(
		id,
		userID,
		displayName,
		description,
		provider,
		baseURL,
		baseModel,
		apiKey,
		visibility,
		createTime,
		updateTime,
		nil,
		version,
	), nil
}
