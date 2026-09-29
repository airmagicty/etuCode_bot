package usecases

import (
	"context"
	"errors"
	"fmt"
	errors2 "github.com/abelith/etu-bot/internal/errors"
	"github.com/abelith/etu-bot/internal/infrastructure/events"
	"github.com/abelith/etu-bot/internal/models"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"strings"
)

func (uc *UseCases) GetHouses(ctx context.Context, latitude, longitude float64) ([]*models.House, error) {
	houses, err := uc.hq.GetNearbyHouses(ctx, latitude, longitude, defaultEpsMeters)
	if errors.Is(err, errors2.ErrNoNearbyHouses) {
		return []*models.House{
			{
				Address: "По умолчанию",
			},
		}, nil
	}
	if err != nil {
		return nil, err
	}

	return houses, nil
}

func (uc *UseCases) AddInhabitant(ctx context.Context, inhabitant *models.Inhabitant) error {
	if err := uc.hc.AddInhabitant(ctx, inhabitant); err != nil {
		return err
	}

	events.Log.Write(map[string]any{"type": "inhabitant_added", "id": inhabitant.User.Id, "addr": inhabitant.HouseAddress})
	return nil
}

func (uc *UseCases) AddEmployee(ctx context.Context, id int, token string) (string, error) {
	log.Ctx(ctx).Debug().Int("user_id", id).Msg("adding employee")
	parts := strings.Split(token, ":")
	if len(parts) < 2 {
		return "", errors.New("invalid token format")
	}
	token = parts[1]
	tokenUUID, err := uuid.Parse(token)
	if err != nil {
		return "", fmt.Errorf("AddEmployee: failed to parse uuid: %w", err)
	}

	name, err := uc.oc.AddEmployee(ctx, id, tokenUUID)
	if err != nil {
		return "", fmt.Errorf("AddEmployee: failed to add employee: %w", err)
	}

	events.Log.Write(map[string]any{"type": "employee_added", "id": id, "org_name": name})
	return name, nil
}

func (uc *UseCases) ParseAddress(ctx context.Context, addr string) (lat float64, long float64, err error) {
	return uc.geo.ParseAddress(ctx, addr)
}

func (uc *UseCases) CheckUserRole(ctx context.Context, userID int) (string, error) {
	log.Ctx(ctx).Debug().Int("user_id", userID).Msg("checking user role")
	ok, err := uc.hq.CheckUserInHouse(ctx, userID)
	if err != nil {
		log.Ctx(ctx).Warn().Err(err).Send()
	}

	if ok {
		return "inhabitant", nil
	}

	ok, err = uc.oq.CheckUserInOrg(ctx, userID)
	if err != nil {
		return "", err
	}

	if ok {
		return "org_member", nil
	}

	return "", errors.New("no role")
}
