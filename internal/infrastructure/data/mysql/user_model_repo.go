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

var _ repo.UserModel = (*userModelRepo)(nil)

type userModelRepo struct {
	db         *sql.DB
	dispatcher *domainevent.Dispatcher
	log        *slog.Logger
}

func NewUserModelRepo(
	db *sql.DB,
	dispatcher *domainevent.Dispatcher,
	log *slog.Logger,
) repo.UserModel {
	return &userModelRepo{
		db:         db,
		dispatcher: dispatcher,
		log:        log,
	}
}

type repoUserModelScanner interface {
	Scan(dest ...any) error
}

func (r *userModelRepo) FindByID(ctx context.Context, userModelID vo.UserModelID) (*entity.UserModel, error) {
	const query = `
		SELECT
			id,
			user_id,
			model_id,
			create_time,
			update_time,
			version
		FROM user_models
		WHERE id = ?
		LIMIT 1
	`

	row := executor(ctx, r.db).QueryRowContext(ctx, query, userModelID.String())

	userModel, err := scanRepoUserModel(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		r.log.ErrorContext(ctx,
			"failed to find user model",
			slog.String("user_model_id", userModelID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}

	return userModel, nil
}

func (r *userModelRepo) FindByUserIDAndModelID(ctx context.Context, userID vo.UserID, modelID vo.ModelID) (*entity.UserModel, error) {
	const query = `
		SELECT
			id,
			user_id,
			model_id,
			create_time,
			update_time,
			version
		FROM user_models
		WHERE user_id = ?
			AND model_id = ?
		LIMIT 1
	`

	row := executor(ctx, r.db).QueryRowContext(ctx, query, userID.String(), modelID.String())

	userModel, err := scanRepoUserModel(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		r.log.ErrorContext(ctx,
			"failed to find user model by user ID and model ID",
			slog.String("user_id", userID.String()),
			slog.String("model_id", modelID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}

	return userModel, nil
}

func (r *userModelRepo) Save(ctx context.Context, userModel *entity.UserModel) error {
	if !userModel.IsDirty() {
		return nil
	}

	if userModel.IsRemoved() {
		if !userModel.IsNew() {
			const query = `
				DELETE FROM user_models
				WHERE id = ?
			`

			_, err := executor(ctx, r.db).ExecContext(ctx, query, userModel.ID().String())
			if err != nil {
				r.log.ErrorContext(ctx,
					"failed to delete user model",
					slog.String("user_model_id", userModel.ID().String()),
					slog.Any("error", err),
				)
				return err
			}
		}
	} else {
		if userModel.IsNew() {
			const query = `
				INSERT INTO user_models (
					id,
					user_id,
					model_id,
					create_time,
					update_time,
					version
				)
				VALUES (?, ?, ?, ?, ?, ?)
			`

			if _, err := executor(ctx, r.db).ExecContext(ctx, query,
				userModel.ID().String(),
				userModel.UserID().String(),
				userModel.ModelID().String(),
				userModel.CreateTime(),
				userModel.UpdateTime(),
				userModel.Version(),
			); err != nil {
				var mysqlErr *mysql.MySQLError
				if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
					return repo.ErrUserModelAlreadyExists
				}

				r.log.ErrorContext(ctx,
					"failed to insert user model",
					slog.String("user_model_id", userModel.ID().String()),
					slog.Any("error", err),
				)
				return err
			}
		} else {
			const query = `
				UPDATE user_models
				SET
					update_time = ?,
					version = ?
				WHERE id = ?
					AND version = ?
			`

			result, err := executor(ctx, r.db).ExecContext(ctx, query,
				userModel.UpdateTime(),
				userModel.Version(),
				userModel.ID().String(),
				userModel.Version()-1,
			)
			if err != nil {
				r.log.ErrorContext(ctx,
					"failed to update user model",
					slog.String("user_model_id", userModel.ID().String()),
					slog.Any("error", err),
				)
				return err
			}
			rowsAffected, err := result.RowsAffected()
			if err != nil {
				r.log.ErrorContext(ctx,
					"failed to get user model rows affected",
					slog.String("user_model_id", userModel.ID().String()),
					slog.Any("error", err),
				)
				return err
			}
			if rowsAffected == 0 {
				return repo.ErrUserModelVersionConflict
			}
		}
	}

	for _, domainEvent := range userModel.PullEvents() {
		if err := r.dispatcher.Dispatch(ctx, domainEvent); err != nil {
			r.log.ErrorContext(ctx,
				"failed to dispatch user model domain event",
				slog.String("user_model_id", userModel.ID().String()),
				slog.Any("error", err),
			)
			return err
		}
	}

	userModel.MarkPersisted()

	return nil
}

func scanRepoUserModel(scanner repoUserModelScanner) (*entity.UserModel, error) {
	var (
		idRaw      string
		userIDRaw  string
		modelIDRaw string
		createTime time.Time
		updateTime time.Time
		version    uint32
	)

	if err := scanner.Scan(
		&idRaw,
		&userIDRaw,
		&modelIDRaw,
		&createTime,
		&updateTime,
		&version,
	); err != nil {
		return nil, err
	}

	id, _ := vo.NewUserModelID(idRaw)
	userID := vo.NewUserID(userIDRaw)
	modelID, _ := vo.NewModelID(modelIDRaw)

	return entity.ReconstituteUserModel(
		id,
		userID,
		modelID,
		createTime,
		updateTime,
		nil,
		version,
	), nil
}
