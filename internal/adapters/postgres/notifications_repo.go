package postgres

import (
	"context"
	"errors"
	"fmt"
	sq "github.com/Masterminds/squirrel"
	"github.com/abelith/etu-bot/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog/log"
	"slices"
)

func (r *Repository) AddNotification(ctx context.Context, n *models.Notification) (int, error) {
	var notificationID int

	err := r.runTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		selectCluster := sq.Select("c.id").
			From("clusters c").
			Where(sq.Eq{"c.name": n.ClusterName}).
			PlaceholderFormat(sq.Dollar)

		query, args, err := selectCluster.ToSql()
		log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
		if err != nil {
			return fmt.Errorf("AddNotification: failed to build select cluster query: %w", err)
		}

		var clusterID int
		if err := tx.QueryRow(ctx, query, args...).Scan(&clusterID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("AddNotification: cluster %q not found: %w", n.ClusterName, err)
			}
			return fmt.Errorf("AddNotification: failed to find cluster: %w", err)
		}

		insertNotification := sq.Insert("notifications").
			Columns("user_id", "cluster_id", "source_id", "priority").
			Values(n.UserID, clusterID, n.SourceID, int32(n.Priority)).
			Suffix("RETURNING id").
			PlaceholderFormat(sq.Dollar)

		query, args, err = insertNotification.ToSql()
		log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
		if err != nil {
			return fmt.Errorf("AddNotification: failed to build insert notification query: %w", err)
		}
		if err := tx.QueryRow(ctx, query, args...).Scan(&notificationID); err != nil {
			return fmt.Errorf("AddNotification: failed to insert notification: %w", err)
		}

		for _, tag := range n.Tags {
			tagID, err := r.upsertTag(ctx, tx, tag)
			if err != nil {
				return fmt.Errorf("AddNotification: failed to upsert tag %q: %w", tag, err)
			}

			insertTag := sq.Insert("notifications_tags").
				Columns("notification_id", "tag_id").
				Values(notificationID, tagID).
				PlaceholderFormat(sq.Dollar)

			query, args, err = insertTag.ToSql()
			log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
			if err != nil {
				return fmt.Errorf("AddNotification: failed to build insert notifications_tags query: %w", err)
			}
			if _, err := tx.Exec(ctx, query, args...); err != nil {
				return fmt.Errorf("AddNotification: failed to link notification to tag: %w", err)
			}
		}

		return nil
	})
	if err != nil {
		return 0, err
	}

	return notificationID, nil
}

func (r *Repository) upsertTag(ctx context.Context, tx pgx.Tx, tag string) (int, error) {
	upsertTag := sq.Insert("tags").
		Columns("tag").
		Values(tag).
		Suffix("ON CONFLICT (tag) DO UPDATE SET tag = EXCLUDED.tag RETURNING id").
		PlaceholderFormat(sq.Dollar)

	query, args, err := upsertTag.ToSql()
	log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
	if err != nil {
		return 0, fmt.Errorf("upsertTag: failed to build upsert tag query: %w", err)
	}

	var tagID int
	if err := tx.QueryRow(ctx, query, args...).Scan(&tagID); err != nil {
		return 0, fmt.Errorf("upsertTag: failed to upsert tag: %w", err)
	}

	return tagID, nil
}

func (r *Repository) AddNotifyTasks(ctx context.Context, notificationID int) error {
	recipients := sq.Select("uh.user_id", "n.id AS notification_id").
		Distinct().
		From("notifications n").
		Join("clusters_houses ch ON ch.cluster_id = n.cluster_id").
		Join("users_houses uh ON uh.house_id = ch.house_id").
		Join("users u ON u.id = uh.user_id AND u.active = true").
		Where(sq.Eq{"n.id": notificationID}).
		Where("uh.user_id <> n.user_id").
		Where(`(
	n.priority = 0
	OR (
		NOT EXISTS (
			SELECT 1
			FROM notifications_tags nt
			JOIN users_tags ut ON ut.tag_id = nt.tag_id AND ut.user_id = uh.user_id AND ut.excluded = true
			WHERE nt.notification_id = n.id
		)
		AND NOT EXISTS (
			SELECT 1 FROM users_ignored_priorities uip
			WHERE uip.user_id = uh.user_id AND uip.priority = n.priority
		)
		AND NOT EXISTS (
			SELECT 1 FROM users_ignored_users uiu
			WHERE uiu.user_id = uh.user_id AND uiu.sender_id = n.user_id
		)
	)
)`)

	insertTasks := sq.Insert("notifications_tasks").
		Columns("user_id", "notification_id").
		Select(recipients).
		Suffix(`ON CONFLICT (user_id, notification_id)
			DO UPDATE SET notification_id = EXCLUDED.notification_id
			RETURNING (xmax = 0) AS inserted`).
		PlaceholderFormat(sq.Dollar)

	query, args, err := insertTasks.ToSql()
	if err != nil {
		return fmt.Errorf("AddNotifyTasks: failed to build query: %w", err)
	}

	log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("AddNotifyTasks: failed to add notify tasks: %w", err)
	}
	defer rows.Close()

	var inserted, existing int
	for rows.Next() {
		var isNew bool
		if err := rows.Scan(&isNew); err != nil {
			return fmt.Errorf("AddNotifyTasks: failed to scan: %w", err)
		}
		if isNew {
			inserted++
		} else {
			existing++
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("AddNotifyTasks: rows err: %w", err)
	}

	log.Ctx(ctx).Debug().
		Int("recipients_matched", inserted+existing).
		Int("new_tasks", inserted).
		Int("already_existed", existing).
		Msg("notify tasks processed")

	return nil
}

func (r *Repository) GetBatch(ctx context.Context, batchSize int) ([]models.NotificationTask, error) {
	selectTasks := sq.Select(
		"nt.task_id",
		"nt.notification_id",
		"nt.user_id",
		"n.user_id",
		"n.source_id",
		"COALESCE(n.priority, 5)",
		`COALESCE((
			SELECT array_agg(t.tag ORDER BY t.tag)
			FROM notifications_tags ntg
			JOIN tags t ON t.id = ntg.tag_id
			WHERE ntg.notification_id = n.id
		), '{}')`,
	).
		From("notifications_tasks nt").
		Join("notifications n ON n.id = nt.notification_id").
		Where(sq.Eq{"nt.status": "pending"}).
		OrderBy("nt.created_at ASC").
		Limit(uint64(batchSize)).
		PlaceholderFormat(sq.Dollar)

	query, args, err := selectTasks.ToSql()
	log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
	if err != nil {
		return nil, fmt.Errorf("GetBatch: failed to build query: %w", err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("GetBatch: failed to query notification tasks: %w", err)
	}
	defer rows.Close()

	tasks := make([]models.NotificationTask, 0, batchSize)
	for rows.Next() {
		var task models.NotificationTask
		if err := rows.Scan(
			&task.TaskID,
			&task.NotificationID,
			&task.UserID,
			&task.SenderID,
			&task.SourceID,
			&task.Priority,
			&task.Tags,
		); err != nil {
			return nil, fmt.Errorf("GetBatch: failed to scan notification task: %w", err)
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("GetBatch: rows error: %w", err)
	}

	return tasks, nil
}

func (r *Repository) AckBatch(ctx context.Context, ids []int) error {
	if len(ids) == 0 {
		return nil
	}

	updateTasks := sq.Update("notifications_tasks").
		Set("status", notificationTaskStatusSent).
		Where(sq.Eq{"task_id": ids}).
		PlaceholderFormat(sq.Dollar)

	query, args, err := updateTasks.ToSql()
	log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
	if err != nil {
		return fmt.Errorf("AckBatch: failed to build query: %w", err)
	}
	if _, err := r.pool.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("AckBatch: failed to ack batch: %w", err)
	}

	return nil
}

func (r *Repository) IgnoreTags(ctx context.Context, userID int, tags []string) error {
	if len(tags) == 0 {
		return nil
	}

	tags = slices.Clone(tags)
	slices.Sort(tags)
	tags = slices.Compact(tags)

	return r.runTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		for _, tag := range tags {
			tagID, err := r.upsertTag(ctx, tx, tag)
			if err != nil {
				return fmt.Errorf("IgnoreTags: failed to upsert tag %q: %w", tag, err)
			}

			upsertIgnore := sq.Insert("users_tags").
				Columns("user_id", "tag_id", "excluded").
				Values(userID, tagID, true).
				Suffix("ON CONFLICT (user_id, tag_id) DO UPDATE SET excluded = true").
				PlaceholderFormat(sq.Dollar)

			query, args, err := upsertIgnore.ToSql()
			log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
			if err != nil {
				return fmt.Errorf("IgnoreTags: failed to build query: %w", err)
			}
			if _, err := tx.Exec(ctx, query, args...); err != nil {
				return fmt.Errorf("IgnoreTags: failed to ignore tag %q: %w", tag, err)
			}
		}

		return nil
	})
}

func (r *Repository) IgnorePriority(ctx context.Context, userID int, priority models.Priority) error {
	insertIgnore := sq.Insert("users_ignored_priorities").
		Columns("user_id", "priority").
		Values(userID, int32(priority)).
		Suffix("ON CONFLICT (user_id, priority) DO NOTHING").
		PlaceholderFormat(sq.Dollar)

	query, args, err := insertIgnore.ToSql()
	log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
	if err != nil {
		return fmt.Errorf("IgnorePriority: failed to build query: %w", err)
	}
	if _, err := r.pool.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("IgnorePriority: failed to ignore priority: %w", err)
	}

	return nil
}

func (r *Repository) IgnoreSender(ctx context.Context, userID, senderID int) error {
	insertIgnore := sq.Insert("users_ignored_users").
		Columns("user_id", "sender_id").
		Values(userID, senderID).
		Suffix("ON CONFLICT (user_id, sender_id) DO NOTHING").
		PlaceholderFormat(sq.Dollar)

	query, args, err := insertIgnore.ToSql()
	log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
	if err != nil {
		return fmt.Errorf("IgnoreSender: failed to build query: %w", err)
	}
	if _, err := r.pool.Exec(ctx, query, args...); err != nil {
		return fmt.Errorf("IgnoreSender: failed to ignore sender: %w", err)
	}

	return nil
}
