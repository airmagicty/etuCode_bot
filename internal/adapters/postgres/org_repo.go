package postgres

import (
	"context"
	"errors"
	"fmt"
	sq "github.com/Masterminds/squirrel"
	errors2 "github.com/abelith/etu-bot/internal/errors"
	"github.com/abelith/etu-bot/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog/log"
)

func (r *Repository) AddEmployee(ctx context.Context, userID int, token uuid.UUID) (string, error) {
	selectToken := sq.Select("organizations.id", "organizations.name").
		From("tokens").
		Join("organizations ON organizations.id = tokens.org_id").
		Where(sq.Eq{"tokens.id": token}).
		PlaceholderFormat(sq.Dollar)

	query, args, err := selectToken.ToSql()
	log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
	if err != nil {
		return "", fmt.Errorf("AddEmployee: failed to build query: %w", err)
	}

	var orgID int
	var orgName string
	if err := r.pool.QueryRow(ctx, query, args...).Scan(&orgID, &orgName); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", errors2.ErrInvalidToken
		}
		return "", fmt.Errorf("AddEmployee: failed to find token: %w", err)
	}

	err = r.runTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		deleteToken := sq.Delete("tokens").
			Where(sq.Eq{"id": token}).
			PlaceholderFormat(sq.Dollar)

		query, args, err := deleteToken.ToSql()
		log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
		if err != nil {
			return fmt.Errorf("AddEmployee: failed to build query: %w", err)
		}

		res, err := tx.Exec(ctx, query, args...)
		if err != nil {
			return fmt.Errorf("AddEmployee: failed to delete token: %w", err)
		}
		if res.RowsAffected() == 0 {
			return errors2.ErrInvalidToken
		}

		insertUser := sq.Insert("users").
			Columns("id", "user_name").
			Values(userID, "").
			Suffix("ON CONFLICT (id) DO NOTHING").
			PlaceholderFormat(sq.Dollar)

		query, args, err = insertUser.ToSql()
		log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
		if err != nil {
			return fmt.Errorf("AddEmployee: failed build query: %w", err)
		}
		if _, err := tx.Exec(ctx, query, args...); err != nil {
			return fmt.Errorf("AddEmployee: failed to insert user: %w", err)
		}

		insertUserOrg := sq.Insert("users_organizations").
			Columns("user_id", "org_id", "role").
			Values(userID, orgID, "employee").
			Suffix("ON CONFLICT (user_id, org_id) DO NOTHING").
			PlaceholderFormat(sq.Dollar)

		query, args, err = insertUserOrg.ToSql()
		log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
		if err != nil {
			return fmt.Errorf("AddEmployee: failed to build query: %w", err)
		}
		if _, err := tx.Exec(ctx, query, args...); err != nil {
			return fmt.Errorf("AddEmployee: failed to link user to organization: %w", err)
		}

		return nil
	})
	if err != nil {
		return "", err
	}

	return orgName, nil
}

func (r *Repository) GetIDByUserID(ctx context.Context, userID int) (int, error) {
	selectOrg := sq.Select("org_id").
		From("users_organizations").
		Where(sq.Eq{"user_id": userID}).
		OrderBy("created_at ASC").
		Limit(1).
		PlaceholderFormat(sq.Dollar)

	query, args, err := selectOrg.ToSql()
	log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
	if err != nil {
		return 0, fmt.Errorf("GetIDByUserID: failed to build query: %w", err)
	}

	var orgID int
	if err := r.pool.QueryRow(ctx, query, args...).Scan(&orgID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, fmt.Errorf("GetIDByUserID: user %d is not a member of any organization", userID)
		}
		return 0, fmt.Errorf("GetIDByUserID: failed to find organization: %w", err)
	}

	return orgID, nil
}

func (r *Repository) GetOrgMemberMe(ctx context.Context, userID int) (*models.OrgMemberMe, error) {
	selectMember := sq.Select(
		"u.id", "u.user_name", "u.active",
		"uo.org_id", "uo.role",
		"o.id", "o.name", "o.description",
	).
		From("users_organizations uo").
		Join("users u ON u.id = uo.user_id").
		Join("organizations o ON o.id = uo.org_id").
		Where(sq.Eq{"uo.user_id": userID}).
		OrderBy("uo.created_at ASC").
		Limit(1).
		PlaceholderFormat(sq.Dollar)

	query, args, err := selectMember.ToSql()
	log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
	if err != nil {
		return nil, err
	}

	result := &models.OrgMemberMe{}
	var description *string

	err = r.pool.QueryRow(ctx, query, args...).Scan(
		&result.OrgMember.User.Id, &result.OrgMember.User.Name, &result.OrgMember.User.Active,
		&result.OrgMember.OrgID, &result.OrgMember.Role,
		&result.Org.Id, &result.Org.Name, &description,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("GetOrgMemberMe: user %d is not a member of any organization", userID)
		}
		return nil, fmt.Errorf("GetOrgMemberMe: failed to query: %w", err)
	}
	if description != nil {
		result.Org.Description = *description
	}

	selectCluster := sq.Select("c.name", "COUNT(ch.house_id)").
		From("clusters c").
		LeftJoin("clusters_houses ch ON ch.cluster_id = c.id").
		Where(sq.Eq{"c.org_id": result.OrgMember.OrgID}).
		GroupBy("c.id", "c.name").
		OrderBy("c.created_at ASC").
		Limit(1).
		PlaceholderFormat(sq.Dollar)

	query, args, err = selectCluster.ToSql()
	log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
	if err != nil {
		return nil, fmt.Errorf("GetOrgMemberMe: failed to build selectCluster query: %w", err)
	}

	err = r.pool.QueryRow(ctx, query, args...).Scan(&result.ClusterStat.Name, &result.ClusterStat.HousesNumber)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("GetOrgMemberMe: failed to query selectCluster: %w", err)
	}

	return result, nil
}

func (r *Repository) CheckUserInOrg(ctx context.Context, userID int) (bool, error) {
	selectQuery := sq.Select("1").
		From("users_organizations").
		Where(sq.Eq{"user_id": userID}).
		Limit(1).
		PlaceholderFormat(sq.Dollar)

	query, args, err := selectQuery.ToSql()
	log.Ctx(ctx).Debug().Str("query", query).Any("args", args).Msg("executing query")
	if err != nil {
		return false, fmt.Errorf("CheckUserInOrg: failed to build selectQuery: %w", err)
	}

	var exists int
	err = r.pool.QueryRow(ctx, query, args...).Scan(&exists)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("CheckUserInOrg: failed to query selectQuery: %w", err)
	}

	return true, nil
}
