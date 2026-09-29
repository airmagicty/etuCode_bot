package middleware

import (
	"errors"
	errors2 "github.com/abelith/etu-bot/internal/errors"
	mcontext "github.com/abelith/etu-bot/pkg/maxlib/context"
	"github.com/abelith/etu-bot/pkg/maxlib/core"
	maxbot "github.com/max-messenger/max-bot-api-client-go/v2"
	"github.com/rs/zerolog/log"
)

func MwErrorResponder(next core.UpdateHandler) core.UpdateHandler {
	return core.HandlerFunc(func(c *mcontext.Context) error {
		err := next.HandleUpdate(c)
		if errors.Is(err, errors2.ErrNoNearbyHouses) {
			return c.Respond(maxbot.NewMessage().SetText("Ближайшие дома не найдены"))
		}
		if err != nil {
			return c.Respond(maxbot.NewMessage().SetText("Произошла неизвестная ошибка. Попробуйте снова"))
		}
		return nil
	})
}

func MwLoggerInjector(next core.UpdateHandler) core.UpdateHandler {
	return core.HandlerFunc(func(c *mcontext.Context) error {
		ctx := log.Logger.With().Int64("user_id", c.Update().UserID).
			Logger().WithContext(c.Context())
		c.SetContext(ctx)
		return next.HandleUpdate(c)
	})
}

func MwDebugState(next core.UpdateHandler) core.UpdateHandler {
	return core.HandlerFunc(func(c *mcontext.Context) error {
		log.Debug().Any("state", c.State()).Any("update", c.Update()).Send()
		return next.HandleUpdate(c)
	})
}

func MwErrorLogger(next core.UpdateHandler) core.UpdateHandler {
	return core.HandlerFunc(func(c *mcontext.Context) error {
		if err := next.HandleUpdate(c); err != nil {
			log.Ctx(c).Err(err).Send()
			return err
		}
		return nil
	})
}
