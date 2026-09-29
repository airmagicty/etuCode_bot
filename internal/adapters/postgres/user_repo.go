package postgres

import (
	"context"
	"fmt"
	sq "github.com/Masterminds/squirrel"
	"github.com/abelith/etu-bot/internal/models"
	"github.com/rs/zerolog/log"
	"time"
)

func (r *Repository) Update(ctx context.Context, update models.UserUpdate) error {
	builder := sq.Update("users").
		Set("updated_at", time.Now()).
		Where(sq.Eq{"id": update.Id}).
		PlaceholderFormat(sq.Dollar)

	if update.Name != nil {
		builder = builder.Set("user_name", *update.Name)
	}
	if update.Active != nil {
		builder = builder.Set("active", *update.Active)
	}

	query, args, err := builder.ToSql()
	log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
	if err != nil {
		return fmt.Errorf("Update: failed to build query: %w", err)
	}
	if _, err := r.pool.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("Update: failed to exec query: %w", err)
	}

	return nil
}

func (r *Repository) Delete(ctx context.Context, id int) error {
	deleteUser := sq.Delete("users").
		Where(sq.Eq{"id": id}).
		PlaceholderFormat(sq.Dollar)

	query, args, err := deleteUser.ToSql()
	log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
	if err != nil {
		return fmt.Errorf("Delete: failed to build query: %w", err)
	}
	if _, err := r.pool.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("Delete: failed to build query: %w", err)
	}

	return nil
}
