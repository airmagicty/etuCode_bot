package stubs

import (
	"context"
	"fmt"
	"github.com/abelith/etu-bot/internal/models"
)

type UseCaseStub struct{}

func (us *UseCaseStub) AddEmployee(_ context.Context, _ int, _ string) (string, error) {
	return "stub-org", nil
}

func (us *UseCaseStub) GetUserOrg(_ context.Context, id int) (*models.OrgMemberMe, error) {
	return &models.OrgMemberMe{
		OrgMember: models.OrgMember{
			User: models.User{
				Id:     id,
				Name:   "stub-user",
				Active: true,
			},
		},
		Org: models.Organization{
			Id:          0,
			Name:        "stub-org",
			Description: "stub-org description",
		},
		ClusterStat: models.ClusterStat{
			Name:         "stub-cluster",
			HousesNumber: 0,
		},
	}, nil
}

func (us *UseCaseStub) ChangeUserName(_ context.Context, _ int, _ string) error {
	return nil
}

func (us *UseCaseStub) ActivateUser(_ context.Context, _ int) error {
	return nil
}

func (us *UseCaseStub) DeactivateUser(_ context.Context, _ int) error {
	return nil
}

func (us *UseCaseStub) ParseAddress(_ context.Context, _ string) (lat float64, long float64, err error) {
	return 0, 0, nil
}

func (us *UseCaseStub) CreateCluster(_ context.Context, _ int, _ string, _ []models.Coordinates) error {
	return nil
}

func (us *UseCaseStub) GetClusterNames(_ context.Context, _ int) ([]string, error) {
	return []string{"stub-cluster"}, nil
}

func (us *UseCaseStub) CheckUserRole(_ context.Context, _ int) (string, error) {
	return "inhabitant", nil
}

func (us *UseCaseStub) IgnoreTags(_ context.Context, _ int, _ []string) error {
	return nil
}

func (us *UseCaseStub) IgnorePriority(_ context.Context, _ int, _ models.Priority) error {
	return nil
}

func (us *UseCaseStub) IgnoreSender(_ context.Context, _, _ int) error {
	return nil
}

func (us *UseCaseStub) GetClusterName(_ context.Context, _ int) (string, error) {
	return "stub-cluster", nil
}

func (us *UseCaseStub) Notify(_ context.Context, _ *models.Notification, _ string) error {
	return nil
}

func (us *UseCaseStub) VerifyOrganization(_ context.Context, _ string) (string, error) {
	fmt.Println("VerifyOrganization called")
	return "OrgName", nil
}

func (us *UseCaseStub) GetHouses(_ context.Context, _, _ float64) ([]*models.House, error) {
	fmt.Println("GetHouses called")
	houses := []*models.House{
		{
			Address:     "1/1/1",
			Longitude:   0,
			Latitude:    0,
			Inhabitants: 123,
		},
		{
			Address:     "2/2/2",
			Longitude:   0,
			Latitude:    0,
			Inhabitants: 1234,
		},
	}
	return houses, nil
}

func (us *UseCaseStub) AddInhabitant(_ context.Context, _ *models.Inhabitant) error {
	fmt.Println("AddInhabitant called")
	return nil
}

func (us *UseCaseStub) DeleteUser(_ context.Context, _ int) error {
	fmt.Println("DeleteUser called")
	return nil
}

type TagParserStub struct{}

func (t *TagParserStub) ParseTags(_ context.Context, _ string) ([]string, error) {
	return []string{"музыка", "гитара", "рок"}, nil
}
