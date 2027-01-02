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

var _ query.UserModel = (*userModelQuery)(nil)

type userModelQuery struct {
	db  *sql.DB
	log *slog.Logger
}

func NewUserModelQuery(
	db *sql.DB,
	log *slog.Logger,
) query.UserModel {
	return &userModelQuery{
		db:  db,
		log: log,
	}
}

type queryUserModelScanner interface {
	Scan(dest ...any) error
}

func (q *userModelQuery) Find(ctx context.Context, userID vo.UserID, userModelID vo.UserModelID, scope query.UserModelScope) (*common.UserModelResult, error) {
	var row *sql.Row
	if scope.UserID.Equal(userID) {
		const query = `
			SELECT
				id,
				user_id,
				model_id,
				create_time,
				update_time
			FROM user_models
			WHERE id = ?
				AND user_id = ?
			LIMIT 1
		`

		row = executor(ctx, q.db).QueryRowContext(ctx, query,
			userModelID.String(),
			userID.String(),
		)
	} else {
		const query = `
			SELECT
				um.id,
				um.user_id,
				um.model_id,
				um.create_time,
				um.update_time
			FROM user_models um
			INNER JOIN models m ON m.id = um.model_id
			WHERE um.id = ?
				AND um.user_id = ?
				AND (m.visibility = ? OR m.user_id = ?)
			LIMIT 1
		`

		row = executor(ctx, q.db).QueryRowContext(ctx, query,
			userModelID.String(),
			userID.String(),
			visibilityPublic,
			scope.UserID.String(),
		)
	}

	userModel, err := scanQueryUserModel(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		q.log.ErrorContext(ctx,
			"failed to find user model",
			slog.String("user_model_id", userModelID.String()),
			slog.String("user_id", userID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}

	return &userModel, nil
}

func (q *userModelQuery) BatchFind(ctx context.Context, userID vo.UserID, userModelIDs []vo.UserModelID, scope query.UserModelScope) (map[vo.UserModelID]common.UserModelResult, error) {
	results := make(map[vo.UserModelID]common.UserModelResult, len(userModelIDs))
	if len(userModelIDs) == 0 {
		return results, nil
	}

	placeholders := make([]string, len(userModelIDs))
	args := make([]any, 0, len(userModelIDs)+3)

	for i, userModelID := range userModelIDs {
		placeholders[i] = "?"
		args = append(args, userModelID.String())
	}

	var query string
	if scope.UserID.Equal(userID) {
		args = append(args, userID.String())
		query = `
			SELECT
				id,
				user_id,
				model_id,
				create_time,
				update_time
			FROM user_models
			WHERE id IN (` + strings.Join(placeholders, ", ") + `)
				AND user_id = ?
		`
	} else {
		args = append(args, userID.String(), visibilityPublic, scope.UserID.String())
		query = `
			SELECT
				um.id,
				um.user_id,
				um.model_id,
				um.create_time,
				um.update_time
			FROM user_models um
			INNER JOIN models m ON m.id = um.model_id
			WHERE um.id IN (` + strings.Join(placeholders, ", ") + `)
				AND um.user_id = ?
				AND (m.visibility = ? OR m.user_id = ?)
		`
	}

	rows, err := executor(ctx, q.db).QueryContext(ctx, query, args...)
	if err != nil {
		q.log.ErrorContext(ctx,
			"failed to batch find user models",
			slog.Int("user_model_count", len(userModelIDs)),
			slog.String("user_id", userID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}
	defer rows.Close()

	userModels := make(map[string]common.UserModelResult, len(userModelIDs))
	for rows.Next() {
		userModel, err := scanQueryUserModel(rows)
		if err != nil {
			q.log.ErrorContext(ctx,
				"failed to scan user model during batch find",
				slog.Any("error", err),
			)
			return nil, err
		}

		userModels[userModel.ID] = userModel
	}

	if err := rows.Err(); err != nil {
		q.log.ErrorContext(ctx,
			"failed to iterate user models during batch find",
			slog.Any("error", err),
		)
		return nil, err
	}

	for _, userModelID := range userModelIDs {
		if userModel, ok := userModels[userModelID.String()]; ok {
			results[userModelID] = userModel
		}
	}

	return results, nil
}

func (q *userModelQuery) BatchFindByModelIDs(ctx context.Context, userID vo.UserID, modelIDs []vo.ModelID, scope query.UserModelScope) (map[vo.ModelID]common.UserModelResult, error) {
	results := make(map[vo.ModelID]common.UserModelResult, len(modelIDs))
	if len(modelIDs) == 0 {
		return results, nil
	}

	placeholders := make([]string, len(modelIDs))
	args := make([]any, 0, len(modelIDs)+3)
	args = append(args, userID.String())

	for i, modelID := range modelIDs {
		placeholders[i] = "?"
		args = append(args, modelID.String())
	}

	var query string
	if scope.UserID.Equal(userID) {
		query = `
			SELECT
				id,
				user_id,
				model_id,
				create_time,
				update_time
			FROM user_models
			WHERE user_id = ?
				AND model_id IN (` + strings.Join(placeholders, ", ") + `)
		`
	} else {
		args = append(args, visibilityPublic, scope.UserID.String())
		query = `
			SELECT
				um.id,
				um.user_id,
				um.model_id,
				um.create_time,
				um.update_time
			FROM user_models um
			INNER JOIN models m ON m.id = um.model_id
			WHERE um.user_id = ?
				AND um.model_id IN (` + strings.Join(placeholders, ", ") + `)
				AND (m.visibility = ? OR m.user_id = ?)
		`
	}

	rows, err := executor(ctx, q.db).QueryContext(ctx, query, args...)
	if err != nil {
		q.log.ErrorContext(ctx,
			"failed to batch find user models by model ids",
			slog.Int("model_count", len(modelIDs)),
			slog.String("user_id", userID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}
	defer rows.Close()

	userModels := make(map[string]common.UserModelResult, len(modelIDs))
	for rows.Next() {
		userModel, err := scanQueryUserModel(rows)
		if err != nil {
			q.log.ErrorContext(ctx,
				"failed to scan user model during batch find by model ids",
				slog.Any("error", err),
			)
			return nil, err
		}

		userModels[userModel.ModelID] = userModel
	}

	if err := rows.Err(); err != nil {
		q.log.ErrorContext(ctx,
			"failed to iterate user models during batch find by model ids",
			slog.Any("error", err),
		)
		return nil, err
	}

	for _, modelID := range modelIDs {
		if userModel, ok := userModels[modelID.String()]; ok {
			results[modelID] = userModel
		}
	}

	return results, nil
}

type userModelCursor struct {
	ActorID string    `json:"actor_id"`
	UserID  string    `json:"user_id"`
	Time    time.Time `json:"time"`
	ID      string    `json:"id"`
}

func (q *userModelQuery) List(ctx context.Context, userID vo.UserID, scope query.UserModelScope, pageSize int32, pageToken string) ([]common.UserModelResult, string, error) {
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
					model_id,
					create_time,
					update_time
				FROM user_models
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
					um.id,
					um.user_id,
					um.model_id,
					um.create_time,
					um.update_time
				FROM user_models um
				INNER JOIN models m ON m.id = um.model_id
				WHERE um.user_id = ?
					AND (m.visibility = ? OR m.user_id = ?)
				ORDER BY
					um.create_time DESC,
					um.id DESC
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

		var cursor userModelCursor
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
					model_id,
					create_time,
					update_time
				FROM user_models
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
					um.id,
					um.user_id,
					um.model_id,
					um.create_time,
					um.update_time
				FROM user_models um
				INNER JOIN models m ON m.id = um.model_id
				WHERE um.user_id = ?
					AND (m.visibility = ? OR m.user_id = ?)
					AND (um.create_time, um.id) < (?, ?)
				ORDER BY
					um.create_time DESC,
					um.id DESC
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
			"failed to list user models",
			slog.String("user_id", userID.String()),
			slog.Int("page_size", int(pageSize)),
			slog.Any("error", err),
		)
		return nil, "", err
	}
	defer rows.Close()

	userModels := make([]common.UserModelResult, 0, pageSize)
	for rows.Next() {
		if len(userModels) == int(pageSize) {
			nextCursor := userModelCursor{
				ActorID: scope.UserID.String(),
				UserID:  userID.String(),
				Time:    userModels[len(userModels)-1].CreateTime,
				ID:      userModels[len(userModels)-1].ID,
			}

			data, err := json.Marshal(nextCursor)
			if err != nil {
				q.log.ErrorContext(ctx,
					"failed to marshal user model page token",
					slog.String("user_id", userID.String()),
					slog.Any("error", err),
				)
				return nil, "", err
			}

			return userModels, base64.RawURLEncoding.EncodeToString(data), nil
		}

		userModel, err := scanQueryUserModel(rows)
		if err != nil {
			q.log.ErrorContext(ctx,
				"failed to scan user model during list",
				slog.Any("error", err),
			)
			return nil, "", err
		}

		userModels = append(userModels, userModel)
	}
	if err := rows.Err(); err != nil {
		q.log.ErrorContext(ctx,
			"failed to iterate user models during list",
			slog.Any("error", err),
		)
		return nil, "", err
	}

	return userModels, "", nil
}

func scanQueryUserModel(scanner queryUserModelScanner) (common.UserModelResult, error) {
	var (
		id         string
		userID     string
		modelID    string
		createTime time.Time
		updateTime time.Time
	)

	if err := scanner.Scan(
		&id,
		&userID,
		&modelID,
		&createTime,
		&updateTime,
	); err != nil {
		return common.UserModelResult{}, err
	}

	return common.UserModelResult{
		ID:         id,
		UserID:     userID,
		ModelID:    modelID,
		CreateTime: createTime,
		UpdateTime: updateTime,
	}, nil
}
