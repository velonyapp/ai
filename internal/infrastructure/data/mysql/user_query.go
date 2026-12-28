package mysql

import (
	"context"
	"database/sql"
	"log/slog"

	"github.com/velonyapp/ai/internal/application/query"
	"github.com/velonyapp/ai/internal/domain/vo"
)

var _ query.User = (*userQuery)(nil)

type userQuery struct {
	db  *sql.DB
	log *slog.Logger
}

func NewUserQuery(
	db *sql.DB,
	log *slog.Logger,
) query.User {
	return &userQuery{
		db:  db,
		log: log,
	}
}

func (q *userQuery) Exists(ctx context.Context, userID vo.UserID) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM users
			WHERE id = ?
		)
	`

	var exists bool
	if err := executor(ctx, q.db).QueryRowContext(ctx, query, userID.String()).Scan(&exists); err != nil {
		q.log.ErrorContext(ctx,
			"failed to check if user exists",
			slog.String("user_id", userID.String()),
			slog.Any("error", err),
		)
		return false, err
	}

	return exists, nil
}
