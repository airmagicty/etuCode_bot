package usecases

import (
	"context"
	"github.com/abelith/etu-bot/internal/models"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"sync"
	"time"
)

const (
	defaultBatchSize      = 128
	defaultNotifyInterval = 30 * time.Second
	defaultEpsMeters      = 300
)

type HousingCommand interface {
	AddInhabitant(ctx context.Context, inhabitant *models.Inhabitant) error
	CreateClusterWithHouses(ctx context.Context, cluster *models.Cluster) error
}

type HousingQuery interface {
	GetClusterName(ctx context.Context, userID int) (string, error)
	GetNearbyHouses(ctx context.Context, lat, long, eps float64) ([]*models.House, error)
	GetClusterNamesByOrgID(ctx context.Context, orgID int, cursor string, limit int) ([]string, error)
	CheckUserInHouse(ctx context.Context, userID int) (bool, error)
}

type OrgCommand interface {
	AddEmployee(ctx context.Context, userID int, token uuid.UUID) (string, error)
}

type OrgQuery interface {
	GetIDByUserID(ctx context.Context, userID int) (int, error)
	GetOrgMemberMe(ctx context.Context, userID int) (*models.OrgMemberMe, error)
	CheckUserInOrg(ctx context.Context, userID int) (bool, error)
}

type UserCommand interface {
	Update(ctx context.Context, update models.UserUpdate) error
	Delete(ctx context.Context, id int) error
}

type GeoCoder interface {
	ParseAddress(ctx context.Context, addr string) (lat, long float64, err error)
	ParseCoordinates(ctx context.Context, lat, long float64) (addr string, err error)
}

type TagParser interface {
	ParseTags(ctx context.Context, text string) ([]string, error)
}

type NotificationsCommand interface {
	AddNotification(ctx context.Context, n *models.Notification) (int, error)
	AddNotifyTasks(ctx context.Context, notificationID int) error
	AckBatch(ctx context.Context, ids []int) error
	IgnoreTags(ctx context.Context, userID int, tags []string) error
	IgnorePriority(ctx context.Context, userID int, priority models.Priority) error
	IgnoreSender(ctx context.Context, userID, senderID int) error
}

type NotificationsQuery interface {
	GetBatch(ctx context.Context, batchSize int) ([]models.NotificationTask, error)
}

type Notifier interface {
	Notify(ctx context.Context, task models.NotificationTask) error
}

type UseCases struct {
	hc  HousingCommand
	hq  HousingQuery
	oc  OrgCommand
	oq  OrgQuery
	uc  UserCommand
	geo GeoCoder
	tp  TagParser
	nc  NotificationsCommand
	nq  NotificationsQuery
	n   Notifier
	wg  sync.WaitGroup
}

func NewUseCases(
	hc HousingCommand,
	hq HousingQuery,
	oc OrgCommand,
	oq OrgQuery,
	uc UserCommand,
	geo GeoCoder,
	tp TagParser,
	nc NotificationsCommand,
	nq NotificationsQuery,
	n Notifier,
) *UseCases {
	return &UseCases{
		hc:  hc,
		hq:  hq,
		oc:  oc,
		oq:  oq,
		uc:  uc,
		geo: geo,
		tp:  tp,
		nc:  nc,
		nq:  nq,
		n:   n,
	}
}

func (uc *UseCases) Init(ctx context.Context) {
	uc.wg.Go(func() {
		uc.runNotificationsWorker(ctx)
	})
}

func (uc *UseCases) processBatch(ctx context.Context) error {
	log.Ctx(ctx).Debug().Msg("processing notifications batch")
	tasks, err := uc.nq.GetBatch(ctx, defaultBatchSize)
	if err != nil {
		return err
	}

	acks := make([]int, 0, len(tasks))
	for _, task := range tasks {
		if err := uc.n.Notify(ctx, task); err != nil {
			log.Ctx(ctx).Warn().
				Err(err).
				Int("task_id", task.TaskID).
				Int("user_id", task.UserID).
				Msg("failed to notify, will be retried on next iteration")
			continue
		}
		acks = append(acks, task.TaskID)
	}

	if err := uc.nc.AckBatch(ctx, acks); err != nil {
		return err
	}

	log.Ctx(ctx).Debug().
		Int("success", len(acks)).
		Int("fail", len(tasks)-len(acks)).
		Msg("batch processed")

	return nil
}

func (uc *UseCases) runNotificationsWorker(ctx context.Context) {
	log.Ctx(ctx).Debug().Msg("started notification worker")
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.Tick(defaultNotifyInterval):
			if err := uc.processBatch(ctx); err != nil {
				log.Ctx(ctx).Err(err).Msg("failed to process notifications batch")
			}
		}
	}
}

func (uc *UseCases) Wait() {
	uc.wg.Wait()
}
