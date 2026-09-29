package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	sq "github.com/Masterminds/squirrel"
	"github.com/abelith/etu-bot/internal/infrastructure/events"
	"github.com/rs/zerolog/log"
	"time"
)

func (r *Repository) Write(event events.Event) {
	select {
	case r.ch <- event:
	case <-time.After(r.cfg.WriteTimeout):
	}
}

func (r *Repository) InitLogger(ctx context.Context) {
	go r.readEvents(ctx)
}

func (r *Repository) readEvents(ctx context.Context) {
	batch := make([]events.Event, 0, r.cfg.BatchCap)

	var flushBatch = func() {
		if len(batch) == 0 {
			return
		}

		flushCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), r.cfg.FlushTimeout)
		defer cancel()

		if err := r.sendBatch(flushCtx, batch); err != nil {
			log.Ctx(ctx).Warn().Err(err).Msg("failed to send event batch")
		}
		batch = batch[:0]
	}

	for {
		select {
		case <-ctx.Done():
			flushBatch()
			return
		case event, ok := <-r.ch:
			if !ok {
				flushBatch()
				return
			}

			batch = append(batch, event)
			if len(batch) >= r.cfg.BatchCap {
				flushBatch()
			}
		case <-time.Tick(r.cfg.FlushTimeout):
			flushBatch()
		}
	}
}

func (r *Repository) sendBatch(ctx context.Context, batch []events.Event) error {
	if len(batch) == 0 {
		return nil
	}

	objects := make([]string, 0, len(batch))
	for _, event := range batch {
		data, err := json.Marshal(event)
		if err != nil {
			return fmt.Errorf("sendBatch: failed to marshal json: %w", err)
		}
		objects = append(objects, string(data))
	}

	builder := sq.Insert("event_log").
		Columns("json_data").
		PlaceholderFormat(sq.Dollar)

	for _, obj := range objects {
		builder = builder.Values(obj)
	}

	query, args, err := builder.ToSql()
	log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
	if err != nil {
		return fmt.Errorf("sendBatch: failed to build query: %w", err)
	}

	if _, err := r.pool.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("sendBatch: failed to exec query: %w", err)
	}

	return nil
}
