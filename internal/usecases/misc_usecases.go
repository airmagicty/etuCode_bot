package usecases

import (
	"context"
	"github.com/abelith/etu-bot/internal/infrastructure/events"
)

func (uc *UseCases) DeleteUser(ctx context.Context, id int) error {
	if err := uc.uc.Delete(ctx, id); err != nil {
		return err
	}

	events.Log.Write(map[string]any{"type": "user_deleted", "id": id})
	return nil
}
