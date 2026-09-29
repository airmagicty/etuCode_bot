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
	"github.com/max-messenger/max-bot-api-client-go/v2/model"
	"strconv"
)

type UserMenuUseCases interface {
	GetClusterName(ctx context.Context, userID int) (string, error)
	Notify(ctx context.Context, n *models.Notification, content string) error
}

type UserMenuHandlers struct {
	UseCases UserMenuUseCases
}

func (umh *UserMenuHandlers) Router() *core.Router {
	rt := &core.Router{}
	rt.HandleFunc(umh.MenuHandler, filters.Or(filters.MessageText("Меню"), filters.Command("/menu")))
	rt.HandleFunc(umh.MeHandler, filters.MessageText("Мои данные"))
	rt.HandleFunc(umh.NotificationsSettingsHandler, filters.MessageText("Настройки уведомлений"))
	rt.HandleFunc(umh.NotifyHandler, filters.MessageText("Создать объявление"))
	rt.HandleFunc(umh.notifyHandler1, filters.State(stateNotify1))
	rt.HandleFunc(umh.notifyHandler2, filters.State(stateNotify2))
	rt.HandleFunc(umh.notifyHandler3, filters.State(stateNotify3))
	rt.HandleFunc(umh.notifyHandler4, filters.State(stateNotify4))
	rt.HandleFunc(umh.RequestHandler, filters.MessageText("Создать заявку"))
	rt.HandleFunc(umh.AnalyticsHandler, filters.MessageText("Просмотреть аналитику"))
	return rt
}

func (umh *UserMenuHandlers) MenuHandler(c *mcontext.Context) error {
	msg := maxbot.NewMessage().SetText("Меню").AddKeyboard(inhabitantMenuKb)
	return c.Respond(msg)
}

func (umh *UserMenuHandlers) MeHandler(c *mcontext.Context) error {
	return c.Respond(maxbot.NewMessage().SetText("Будет добавлено позже"))
}

func (umh *UserMenuHandlers) NotificationsSettingsHandler(c *mcontext.Context) error {
	return c.Respond(maxbot.NewMessage().SetText("Будет добавлено позже"))
}

func (umh *UserMenuHandlers) NotifyHandler(c *mcontext.Context) error {
	c.State().SetState(stateNotify1)
	kb := model.NewKeyboard()
	kb.AddRow().AddMessage("Мой дом")
	kb.AddRow().AddMessage("Мой кластер ЖК")
	return c.Respond(maxbot.NewMessage().SetText("Выберите, кто должен получить Ваше обращение").AddKeyboard(kb))
}

func (umh *UserMenuHandlers) RequestHandler(c *mcontext.Context) error {
	return c.Respond(maxbot.NewMessage().SetText("Будет добавлено позже"))
}

func (umh *UserMenuHandlers) AnalyticsHandler(c *mcontext.Context) error {
	return c.Respond(maxbot.NewMessage().SetText("Будет добавлено позже"))
}

func (umh *UserMenuHandlers) notifyHandler1(c *mcontext.Context) error {
	m := c.Update().Message
	if m == nil {
		return errors.New("empty message")
	}

	userID := int(c.Update().UserID)
	clusterName, err := umh.UseCases.GetClusterName(c, userID)
	if err != nil {
		return err
	}

	c.State().Set("notification_cluster", clusterName)
	c.State().SetState(stateNotify2)
	kb := model.NewKeyboard()
	kb.AddRow().AddMessage("Обращение к жильцам")
	kb.AddRow().AddMessage("Торговые сделки")
	kb.AddRow().AddMessage("Прочее")
	return c.Respond(maxbot.NewMessage().SetText("Выберите тип уведомления").AddKeyboard(kb))
}

func (umh *UserMenuHandlers) notifyHandler2(c *mcontext.Context) error {
	m := c.Update().Message
	if m == nil {
		return errors.New("empty message")
	}

	var priority models.Priority
	switch m.Body.Text {
	case "Обращение к жильцам":
		priority = 6
	case "Торговые сделки":
		priority = 7
	case "Прочее":
		priority = 8
	default:
		return c.Respond(maxbot.NewMessage().SetText("Некорректный тип. Попробуйте снова"))
	}

	c.State().Set("notification_priority", fmt.Sprint(priority))
	c.State().SetState(stateNotify3)
	return c.Respond(maxbot.NewMessage().SetText("Введите текст обращения"))
}

func (umh *UserMenuHandlers) notifyHandler3(c *mcontext.Context) error {
	m := c.Update().Message
	if m == nil {
		return errors.New("empty message")
	}

	c.State().Set("notification_mid", m.Body.Mid)
	c.State().Set("notification_content", m.Body.Text)
	c.State().SetState(stateNotify4)

	msg := maxbot.NewMessage().
		SetText("Отправить?").
		AddKeyboard(confirmKb)
	return c.Respond(msg)
}

func (umh *UserMenuHandlers) notifyHandler4(c *mcontext.Context) error {
	m := c.Update().Message
	if m == nil {
		return errors.New("empty message")
	}

	switch m.Body.Text {
	case "Подтвердить":
		clusterName, ok := c.State().Get("notification_cluster")
		if !ok {
			return errors.New("no clusterName")
		}

		mid, ok := c.State().Get("notification_mid")
		if !ok {
			return errors.New("no mid")
		}

		content, ok := c.State().Get("notification_content")
		if !ok {
			return errors.New("no content")
		}

		priorityStr, ok := c.State().Get("notification_priority")
		if !ok {
			return errors.New("no priority")
		}

		priority, err := strconv.ParseInt(priorityStr, 10, 32)
		if err != nil {
			return err
		}

		n := &models.Notification{
			UserID:      int(c.Update().UserID),
			SourceID:    mid,
			ClusterName: clusterName,
			Priority:    models.Priority(priority),
		}
		if err := umh.UseCases.Notify(c, n, content); err != nil {
			return err
		}
		c.State().Clear()
		return c.Respond(maxbot.NewMessage().SetText("Уведомление отправлено").AddKeyboard(menuKb))
	case "Отмена":
		c.State().Clear()
		return c.Respond(maxbot.NewMessage().SetText("Отменено").AddKeyboard(menuKb))
	}

	return nil
}
