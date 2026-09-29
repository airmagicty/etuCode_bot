package handlers

import (
	"context"
	"errors"
	"fmt"
	"github.com/abelith/etu-bot/internal/models"
	mcontext "github.com/abelith/etu-bot/pkg/maxlib/context"
	"github.com/abelith/etu-bot/pkg/maxlib/core"
	"github.com/abelith/etu-bot/pkg/maxlib/filters"
	maxbot "github.com/max-messenger/max-bot-api-client-go/v2"
	"strconv"
	"strings"
)

type CallbackUseCases interface {
	IgnoreTags(ctx context.Context, userID int, tags []string) error
	IgnorePriority(ctx context.Context, userID int, priority models.Priority) error
	IgnoreSender(ctx context.Context, userID, senderID int) error
}

type CallbackHandlers struct {
	UseCases CallbackUseCases
}

func (ch *CallbackHandlers) Router() *core.Router {
	rt := &core.Router{}
	rt.HandleFunc(ch.ignoreTagsHandler, filters.Callback().StartsWith("ignore:tags"))
	rt.HandleFunc(ch.ignorePriorityHandler, filters.Callback().StartsWith("ignore:priority"))
	rt.HandleFunc(ch.ignoreUserHandler, filters.Callback().StartsWith("ignore:user"))
	return rt
}

func (ch *CallbackHandlers) ignoreTagsHandler(c *mcontext.Context) error {
	callback := c.Update().Callback
	if callback == nil {
		return errors.New("empty callback")
	}

	userID := int(callback.User.UserID)

	tags := strings.Split(callback.Payload, ":")
	if len(tags) < 3 {
		return errors.New("no tags")
	}
	tags = tags[2:]

	if err := ch.UseCases.IgnoreTags(c, userID, tags); err != nil {
		return err
	}

	msgText := fmt.Sprintf("Теги %s игнорируются", strings.Join(tags, ", "))
	return c.Respond(maxbot.NewMessage().SetText(msgText))
}

func (ch *CallbackHandlers) ignorePriorityHandler(c *mcontext.Context) error {
	callback := c.Update().Callback
	if callback == nil {
		return errors.New("empty callback")
	}

	userID := int(callback.User.UserID)

	payloadParts := strings.Split(callback.Payload, ":")
	if len(payloadParts) < 3 {
		return errors.New("invalid payload")
	}

	priority, err := strconv.ParseInt(payloadParts[2], 10, 64)
	if err != nil {
		return err
	}

	if err := ch.UseCases.IgnorePriority(c, userID, models.Priority(priority)); err != nil {
		return err
	}

	msgText := fmt.Sprintf("Приоритет %d игнорируется", priority)
	return c.Respond(maxbot.NewMessage().SetText(msgText))
}

func (ch *CallbackHandlers) ignoreUserHandler(c *mcontext.Context) error {
	callback := c.Update().Callback
	if callback == nil {
		return errors.New("empty callback")
	}

	userID := int(callback.User.UserID)

	payloadParts := strings.Split(callback.Payload, ":")
	if len(payloadParts) < 3 {
		return errors.New("invalid payload")
	}

	senderID, err := strconv.ParseInt(payloadParts[2], 10, 64)
	if err != nil {
		return err
	}

	if err := ch.UseCases.IgnoreSender(c, userID, int(senderID)); err != nil {
		return err
	}

	return c.Respond(maxbot.NewMessage().SetText("Автор сообщения игнорируется"))
}
