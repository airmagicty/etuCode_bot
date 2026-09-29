package handlers

import (
	"context"
	mcontext "github.com/abelith/etu-bot/pkg/maxlib/context"
	"github.com/abelith/etu-bot/pkg/maxlib/core"
	"github.com/rs/zerolog/log"
)

type FilterUseCases interface {
	CheckUserRole(ctx context.Context, userID int) (string, error)
}

func MwUserRole(uc FilterUseCases) core.Middleware {
	return func(next core.UpdateHandler) core.UpdateHandler {
		return core.HandlerFunc(func(c *mcontext.Context) error {
			role, err := uc.CheckUserRole(c, int(c.Update().UserID))
			if err != nil {
				log.Ctx(c).Warn().Err(err).Msg("failed to check user role")
				return next.HandleUpdate(c)
			}

			c.State().Set("user_role", role)
			return next.HandleUpdate(c)
		})
	}
}
