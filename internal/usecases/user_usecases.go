package usecases

import "context"

func (uc *UseCases) GetClusterName(ctx context.Context, userID int) (string, error) {
	return uc.hq.GetClusterName(ctx, userID)
}
