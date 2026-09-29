package postgres

import (
	"context"
	"errors"
	"fmt"
	sq "github.com/Masterminds/squirrel"
	errors2 "github.com/abelith/etu-bot/internal/errors"
	"github.com/abelith/etu-bot/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog/log"
)

func (r *Repository) AddInhabitant(ctx context.Context, inhabitant *models.Inhabitant) error {
	return r.runTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		insertUser := sq.Insert("users").
			Columns("id", "user_name").
			Values(inhabitant.User.Id, inhabitant.User.Name).
			Suffix("ON CONFLICT (id) DO UPDATE SET user_name = EXCLUDED.user_name").
			PlaceholderFormat(sq.Dollar)

		query, args, err := insertUser.ToSql()
		if err != nil {
			return fmt.Errorf("AddInhabitant: failed to build inserUser query: %w", err)
		}
		if _, err := tx.Exec(ctx, query, args...); err != nil {
			return fmt.Errorf("AddInhabitant: failed to exec query: %w", err)
		}

		selectHouse := sq.Select("id").
			From("houses").
			Where(sq.Eq{"addr": inhabitant.HouseAddress}).
			PlaceholderFormat(sq.Dollar)

		query, args, err = selectHouse.ToSql()
		log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
		if err != nil {
			return fmt.Errorf("AddInhabitant: failed to build selectHouse query: %w", err)
		}

		var houseID int
		if err := tx.QueryRow(ctx, query, args...).Scan(&houseID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errors.New("house not found")
			}
			return fmt.Errorf("AddInhabitant: failed to find house: %w", err)
		}

		insertLink := sq.Insert("users_houses").
			Columns("user_id", "house_id").
			Values(inhabitant.User.Id, houseID).
			Suffix("ON CONFLICT (user_id) DO UPDATE SET house_id = EXCLUDED.house_id").
			PlaceholderFormat(sq.Dollar)

		query, args, err = insertLink.ToSql()
		log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
		if err != nil {
			return fmt.Errorf("AddInhabitant: failed to build insertLink query: %w", err)
		}
		if _, err := tx.Exec(ctx, query, args...); err != nil {
			return fmt.Errorf("AddInhabitant: failed to link user to house: %w", err)
		}

		return nil
	})
}

func (r *Repository) GetNearbyHouses(ctx context.Context, lat, long, eps float64) ([]*models.House, error) {
	point := fmt.Sprintf("SRID=4326;POINT(%f %f)", long, lat)

	selectHouses := sq.Select(
		"addr",
		"ST_Y(location::geometry)",
		"ST_X(location::geometry)",
		"(SELECT COUNT(*) FROM users_houses WHERE users_houses.house_id = houses.id)",
	).
		From("houses").
		Where("ST_DWithin(location::geography, ?::geography, ?)", point, eps).
		PlaceholderFormat(sq.Dollar)

	query, args, err := selectHouses.ToSql()
	log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
	if err != nil {
		return nil, fmt.Errorf("GetNearbyHouses: failed to build query: %w", err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("GetNearbyHouses: failed to query nearby houses: %w", err)
	}
	defer rows.Close()

	houses := make([]*models.House, 0)
	for rows.Next() {
		house := &models.House{}
		if err := rows.Scan(&house.Address, &house.Latitude, &house.Longitude, &house.Inhabitants); err != nil {
			return nil, fmt.Errorf("GetNearbyHouses: failed to scan houses: %w", err)
		}
		houses = append(houses, house)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("GetNearbyHouses: rows error: %w", err)
	}

	if len(houses) < 1 {
		return nil, errors2.ErrNoNearbyHouses
	}

	return houses, nil
}

func (r *Repository) CreateClusterWithHouses(ctx context.Context, cluster *models.Cluster) error {
	return r.runTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		insertCluster := sq.Insert("clusters").
			Columns("org_id", "name").
			Values(cluster.OrgID, cluster.Name).
			Suffix("RETURNING id").
			PlaceholderFormat(sq.Dollar)

		query, args, err := insertCluster.ToSql()
		log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
		if err != nil {
			return fmt.Errorf("CreateClusterWithHouses: failed to build insertCluster query: %w", err)
		}

		var clusterID int
		if err := tx.QueryRow(ctx, query, args...).Scan(&clusterID); err != nil {
			return fmt.Errorf("CreateClusterWithHouses: failed to query: %w", err)
		}

		for _, house := range cluster.Houses {
			houseID, err := r.upsertHouse(ctx, tx, house)
			if err != nil {
				return fmt.Errorf("CreateClusterWithHouses: failed to upsert house %q: %w", house.Address, err)
			}

			insertLink := sq.Insert("clusters_houses").
				Columns("cluster_id", "house_id").
				Values(clusterID, houseID).
				Suffix("ON CONFLICT (cluster_id, house_id) DO NOTHING").
				PlaceholderFormat(sq.Dollar)

			query, args, err = insertLink.ToSql()
			log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
			if err != nil {
				return fmt.Errorf("CreateClusterWithHouses: failed to build insertLink query: %w", err)
			}
			if _, err := tx.Exec(ctx, query, args...); err != nil {
				return fmt.Errorf("CreateClusterWithHouses: failed to exec insertLink query: %w", err)
			}
		}

		return nil
	})
}

func (r *Repository) upsertHouse(ctx context.Context, tx pgx.Tx, house *models.House) (int, error) {
	selectHouse := sq.Select("id").
		From("houses").
		Where(sq.Eq{"addr": house.Address}).
		PlaceholderFormat(sq.Dollar)

	query, args, err := selectHouse.ToSql()
	log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
	if err != nil {
		return 0, fmt.Errorf("upsertHouse: failed to build selectHouse query: %w", err)
	}

	var houseID int
	err = tx.QueryRow(ctx, query, args...).Scan(&houseID)
	if err == nil {
		return houseID, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, fmt.Errorf("upsertHouse: failed to query selectHouse query: %w", err)
	}

	insertHouse := sq.Insert("houses").
		Columns("addr", "location").
		Values(house.Address, sq.Expr("ST_SetSRID(ST_MakePoint(?, ?), 4326)", house.Longitude, house.Latitude)).
		Suffix("RETURNING id").
		PlaceholderFormat(sq.Dollar)

	query, args, err = insertHouse.ToSql()
	log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
	if err != nil {
		return 0, fmt.Errorf("upsertHouse: failed to build insertHouse query: %w", err)
	}
	if err := tx.QueryRow(ctx, query, args...).Scan(&houseID); err != nil {
		return 0, fmt.Errorf("upsertHouse: failed to query insertHouse query: %w", err)
	}

	return houseID, nil
}

func (r *Repository) GetClusterNamesByOrgID(ctx context.Context, orgID int, cursor string, limit int) ([]string, error) {
	if limit <= 0 {
		limit = clusterNamesDefaultLimit
	}

	builder := sq.Select("name").
		From("clusters").
		Where(sq.Eq{"org_id": orgID}).
		OrderBy("name ASC").
		Limit(uint64(limit)).
		PlaceholderFormat(sq.Dollar)

	if cursor != "" {
		builder = builder.Where(sq.Gt{"name": cursor})
	}

	query, args, err := builder.ToSql()
	log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
	if err != nil {
		return nil, fmt.Errorf("GetClusterNamesByOrgID: failed to build query: %w", err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("GetClusterNamesByOrgID: failed to query: %w", err)
	}
	defer rows.Close()

	names := make([]string, 0)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, fmt.Errorf("GetClusterNamesByOrgID: failed to scan: %w", err)
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("GetClusterNamesByOrgID: rows error: %w", err)
	}

	return names, nil
}

func (r *Repository) CheckUserInHouse(ctx context.Context, userID int) (bool, error) {
	selectQuery := sq.Select("1").
		From("users_houses").
		Where(sq.Eq{"user_id": userID}).
		Limit(1).
		PlaceholderFormat(sq.Dollar)

	query, args, err := selectQuery.ToSql()
	log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
	if err != nil {
		return false, fmt.Errorf("CheckUserInHouse: failed to build select query: %w", err)
	}

	var exists int
	err = r.pool.QueryRow(ctx, query, args...).Scan(&exists)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("CheckUserInHouse: failed to query select query: %w", err)
	}

	return true, nil
}

func (r *Repository) GetClusterName(ctx context.Context, userID int) (string, error) {
	selectCluster := sq.Select("c.name").
		From("users_houses uh").
		Join("clusters_houses ch ON ch.house_id = uh.house_id").
		Join("clusters c ON c.id = ch.cluster_id").
		Where(sq.Eq{"uh.user_id": userID}).
		PlaceholderFormat(sq.Dollar)

	query, args, err := selectCluster.ToSql()
	log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
	if err != nil {
		return "", fmt.Errorf("GetClusterName: failed to build query: %w", err)
	}

	var clusterName string
	if err := r.pool.QueryRow(ctx, query, args...).Scan(&clusterName); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", fmt.Errorf("GetClusterName: cluster not found")
		}
		return "", fmt.Errorf("GetClusterName: failed to query cluster name: %w", err)
	}

	return clusterName, nil
}
