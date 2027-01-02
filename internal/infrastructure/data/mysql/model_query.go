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

var _ query.Model = (*modelQuery)(nil)

type modelQuery struct {
	db  *sql.DB
	log *slog.Logger
}

func NewModelQuery(
	db *sql.DB,
	log *slog.Logger,
) query.Model {
	return &modelQuery{
		db:  db,
		log: log,
	}
}

type queryModelScanner interface {
	Scan(dest ...any) error
}

func (q *modelQuery) Find(ctx context.Context, modelID vo.ModelID, scope query.ModelScope) (*common.ModelResult, error) {
	const query = `
		SELECT
			id,
			user_id,
			display_name,
			description,
			provider,
			base_url,
			base_model,
			api_key IS NOT NULL AS api_key_set,
			visibility,
			create_time,
			update_time
		FROM models
		WHERE id = ?
			AND (visibility = ? OR user_id = ?)
		LIMIT 1
	`

	row := executor(ctx, q.db).QueryRowContext(ctx, query,
		modelID.String(),
		visibilityPublic,
		scope.UserID.String(),
	)

	model, err := scanQueryModel(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		q.log.ErrorContext(ctx,
			"failed to find model",
			slog.String("model_id", modelID.String()),
			slog.Any("error", err),
		)
		return nil, err
	}

	return &model, nil
}

func (q *modelQuery) BatchFind(ctx context.Context, modelIDs []vo.ModelID, scope query.ModelScope) (map[vo.ModelID]common.ModelResult, error) {
	results := make(map[vo.ModelID]common.ModelResult, len(modelIDs))
	if len(modelIDs) == 0 {
		return results, nil
	}

	placeholders := make([]string, len(modelIDs))
	args := make([]any, 0, len(modelIDs)+2)

	for i, modelID := range modelIDs {
		placeholders[i] = "?"
		args = append(args, modelID.String())
	}

	args = append(args, visibilityPublic, scope.UserID.String())

	query := `
		SELECT
			id,
			user_id,
			display_name,
			description,
			provider,
			base_url,
			base_model,
			api_key IS NOT NULL AS api_key_set,
			visibility,
			create_time,
			update_time
		FROM models
		WHERE id IN (` + strings.Join(placeholders, ", ") + `)
			AND (visibility = ? OR user_id = ?)
	`

	rows, err := executor(ctx, q.db).QueryContext(ctx, query, args...)
	if err != nil {
		q.log.ErrorContext(ctx,
			"failed to batch find models",
			slog.Int("model_count", len(modelIDs)),
			slog.Any("error", err),
		)
		return nil, err
	}
	defer rows.Close()

	models := make(map[string]common.ModelResult, len(modelIDs))
	for rows.Next() {
		model, err := scanQueryModel(rows)
		if err != nil {
			q.log.ErrorContext(ctx,
				"failed to scan model during batch find",
				slog.Any("error", err),
			)
			return nil, err
		}

		models[model.ID] = model
	}

	if err := rows.Err(); err != nil {
		q.log.ErrorContext(ctx,
			"failed to iterate models during batch find",
			slog.Any("error", err),
		)
		return nil, err
	}

	for _, modelID := range modelIDs {
		if model, ok := models[modelID.String()]; ok {
			results[modelID] = model
		}
	}

	return results, nil
}

func scanQueryModel(scanner queryModelScanner) (common.ModelResult, error) {
	var (
		id            string
		userID        string
		displayName   string
		description   string
		providerRaw   uint8
		baseURL       string
		baseModel     string
		apiKeySet     bool
		visibilityRaw uint8
		createTime    time.Time
		updateTime    time.Time
	)

	if err := scanner.Scan(
		&id,
		&userID,
		&displayName,
		&description,
		&providerRaw,
		&baseURL,
		&baseModel,
		&apiKeySet,
		&visibilityRaw,
		&createTime,
		&updateTime,
	); err != nil {
		return common.ModelResult{}, err
	}

	return common.ModelResult{
		ID:          id,
		UserID:      userID,
		DisplayName: displayName,
		Description: description,
		Provider:    parseModelProvider(providerRaw),
		BaseURL:     baseURL,
		BaseModel:   baseModel,
		APIKeySet:   apiKeySet,
		Visibility:  parseVisibility(visibilityRaw),
		CreateTime:  createTime,
		UpdateTime:  updateTime,
	}, nil
}
