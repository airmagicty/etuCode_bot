package usecases

import (
	"context"
	"github.com/abelith/etu-bot/internal/models"
)

func (uc *UseCases) IgnoreTags(ctx context.Context, userID int, tags []string) error {
	return uc.nc.IgnoreTags(ctx, userID, tags)
}

func (uc *UseCases) IgnorePriority(ctx context.Context, userID int, priority models.Priority) error {
	return uc.nc.IgnorePriority(ctx, userID, priority)
}

func (uc *UseCases) IgnoreSender(ctx context.Context, userID, senderID int) error {
	return uc.nc.IgnoreSender(ctx, userID, senderID)
}
