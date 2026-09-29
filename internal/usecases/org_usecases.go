package usecases

import (
	"context"
	"fmt"
	"github.com/abelith/etu-bot/internal/infrastructure/events"
	"github.com/abelith/etu-bot/internal/models"
	"github.com/rs/zerolog/log"
)

func (uc *UseCases) GetUserOrg(ctx context.Context, id int) (*models.OrgMemberMe, error) {
	return uc.oq.GetOrgMemberMe(ctx, id)
}

func (uc *UseCases) ChangeUserName(ctx context.Context, id int, name string) error {
	return uc.uc.Update(ctx, models.UserUpdate{
		Id:   id,
		Name: &name,
	})
}

func (uc *UseCases) ActivateUser(ctx context.Context, id int) error {
	t := true
	return uc.uc.Update(ctx, models.UserUpdate{
		Id:     id,
		Active: &t,
	})
}

func (uc *UseCases) DeactivateUser(ctx context.Context, id int) error {
	f := false

	if err := uc.uc.Update(ctx, models.UserUpdate{Id: id, Active: &f}); err != nil {
		return err
	}
	events.Log.Write(map[string]any{"type": "user_deactivated", "user_id": id})
	return nil
}

func (uc *UseCases) CreateCluster(ctx context.Context, userID int, name string, coords []models.Coordinates) error {
	log.Ctx(ctx).Debug().Str("cluster_name", name).Msg("creating cluster from coords")
	orgID, err := uc.oq.GetIDByUserID(ctx, userID)
	if err != nil {
		return err
	}

	houses := make([]*models.House, 0, len(coords))
	for _, coord := range coords {
		addr, err := uc.geo.ParseCoordinates(ctx, coord.Latitude, coord.Longitude)
		if err != nil {
			return fmt.Errorf("failed to parse coordinates: %w", err)
		}
		houses = append(houses, &models.House{
			Address:   addr,
			Latitude:  coord.Latitude,
			Longitude: coord.Longitude,
		})
	}

	cluster := &models.Cluster{
		OrgID:  orgID,
		Name:   name,
		Houses: houses,
	}

	if err := uc.hc.CreateClusterWithHouses(ctx, cluster); err != nil {
		return err
	}

	events.Log.Write(map[string]any{"type": "cluster_created", "cluster_name": cluster.Name, "org_id": cluster.OrgID})
	return nil
}

func (uc *UseCases) GetClusterNames(ctx context.Context, userID int) ([]string, error) {
	orgID, err := uc.oq.GetIDByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	clusterNames, err := uc.hq.GetClusterNamesByOrgID(ctx, orgID, "", 0)
	if err != nil {
		return nil, err
	}
	return clusterNames, nil
}

func (uc *UseCases) Notify(ctx context.Context, n *models.Notification, content string) error {
	log.Ctx(ctx).Debug().
		Str("cluster", n.ClusterName).
		Int("priority", int(n.Priority)).
		Msg("creating notification")

	tags, err := uc.tp.ParseTags(ctx, content)
	if err != nil {
		return err
	}
	n.Tags = tags
	id, err := uc.nc.AddNotification(ctx, n)
	if err != nil {
		return err
	}

	if err := uc.nc.AddNotifyTasks(ctx, id); err != nil {
		return err
	}

	events.Log.Write(map[string]any{"type": "notification_created", "tags": n.Tags, "id": n.Id})
	return nil
}
