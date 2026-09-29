package handlers

import (
	"context"
	mcontext "github.com/abelith/etu-bot/pkg/maxlib/context"
	"github.com/abelith/etu-bot/pkg/maxlib/core"
	"github.com/abelith/etu-bot/pkg/maxlib/filters"
	maxbot "github.com/max-messenger/max-bot-api-client-go/v2"
)

const fallbackMsg = "Сообщение не распознано. Попробуйте снова"

type MiscHandlersUseCases interface {
	DeleteUser(ctx context.Context, id int) error
}

type MiscHandlers struct {
	UseCases MiscHandlersUseCases
}

func (mh *MiscHandlers) Router() *core.Router {
	rt := &core.Router{}
	rt.HandleFunc(mh.BotStoppedHandler, filters.BotStopped())
	rt.HandleFunc(mh.FallbackHandler, filters.Message())
	return rt
}

func (mh *MiscHandlers) BotStoppedHandler(c *mcontext.Context) error {
	return mh.UseCases.DeleteUser(c, int(c.Update().UserID))
}

func (mh *MiscHandlers) FallbackHandler(c *mcontext.Context) error {
	return c.Respond(maxbot.NewMessage().SetText(fallbackMsg).AddKeyboard(menuKb))
}
