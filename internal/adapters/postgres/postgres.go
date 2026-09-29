package postgres

import (
	"context"
	"errors"
	"fmt"
	"github.com/abelith/etu-bot/internal/infrastructure/events"
	"github.com/ilyakaznacheev/cleanenv"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

const (
	notificationTaskStatusSent = "sent"
	clusterNamesDefaultLimit   = 50
)

type Config struct {
	BatchCap     int           `env:"EVENT_LOG_BATCH_SIZE" env-default:"128"`
	WriteTimeout time.Duration `env:"EVENT_LOG_WRITE_TIMEOUT" env-default:"200ms"`
	FlushTimeout time.Duration `env:"EVENT_LOG_FLUSH_TIMEOUT" env-default:"10s"`
}

func NewConfig() (*Config, error) {
	cfg := Config{}
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

type Repository struct {
	cfg  *Config
	pool *pgxpool.Pool
	ch   chan events.Event
}

func NewRepo(cfg *Config, pool *pgxpool.Pool) *Repository {
	return &Repository{
		cfg:  cfg,
		pool: pool,
		ch:   make(chan events.Event, 1),
	}
}

func (r *Repository) runTx(ctx context.Context, fn func(ctx context.Context, tx pgx.Tx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("runTx: failed to begin transaction: %w", err)
	}

	if err := fn(ctx, tx); err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			return fmt.Errorf("runTx: failed to rollback: %w %w", rbErr, err)
		}
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("runTx: failed to commit: %w", err)
	}

	return nil
}
