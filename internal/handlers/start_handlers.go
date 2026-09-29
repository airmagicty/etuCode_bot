package handlers

import (
	"context"
	"errors"
	"fmt"
	errors2 "github.com/abelith/etu-bot/internal/errors"
	"github.com/abelith/etu-bot/internal/models"
	mcontext "github.com/abelith/etu-bot/pkg/maxlib/context"
	"github.com/abelith/etu-bot/pkg/maxlib/core"
	"github.com/abelith/etu-bot/pkg/maxlib/filters"
	maxbot "github.com/max-messenger/max-bot-api-client-go/v2"
	"github.com/max-messenger/max-bot-api-client-go/v2/model"
	"regexp"
)

const (
	stateStart1 = "StateStart1"
	stateStart2 = "StateStart2"
	stateStart3 = "StateStart3"
	stateStart4 = "StateStart4"
	stateStart5 = "StateStart5"
)

const helloMsg = `Добро пожаловать в систему умного города. Так как вы являетесь новым пользователем, заполните следующие данные`
const startMsg0 = "Приветствую, %s. Как к Вам обращаться?"
const startMsg1 = "Если вы организация, а не жилец, можете отправить в чат свой ключ авторизации, подтвердив свой статус"
const startMsg2WithName = "%s, добро пожаловать в систему умного города. Отправьте свою геолокацию, воспользуйтесь госуслугами или введите адрес вручную, чтобы мы могли подключить вас к нужным системам"
const startMsg2WithoutName = "Добро пожаловать в систему умного города. Отправьте свою геолокацию, воспользуйтесь госуслугами или введите адрес вручную, чтобы мы могли подключить вас к нужным системам"
const leaveCurrent = "Оставить текущее"

var tokenRe = regexp.MustCompile(`^token:[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type StarHandlersUseCases interface {
	GetHouses(ctx context.Context, latitude, longitude float64) ([]*models.House, error)
	AddInhabitant(ctx context.Context, inhabitant *models.Inhabitant) error
	AddEmployee(ctx context.Context, id int, token string) (string, error)
	ParseAddress(ctx context.Context, addr string) (lat float64, long float64, err error)
	CheckUserRole(ctx context.Context, userID int) (string, error)
}

type StartHandlers struct {
	UseCases StarHandlersUseCases
}

func (sh *StartHandlers) Router() *core.Router {
	rt := &core.Router{}
	rt.HandleFunc(sh.StartHandler, filters.StartCommand())
	rt.HandleFunc(sh.StartHandler1, filters.State(stateStart1), filters.Message())
	rt.HandleFunc(sh.StartHandler2Organization, filters.State(stateStart2), filters.MessageTextRe(tokenRe))
	rt.HandleFunc(sh.StartHandler2Inhabitant, filters.State(stateStart2), filters.MessageText("Я жилец"))
	rt.HandleFunc(sh.StartHandler3, filters.State(stateStart3), filters.Message())
	rt.HandleFunc(sh.StartHandler4, filters.State(stateStart4), filters.Message())
	rt.HandleFunc(sh.StartHandler5, filters.State(stateStart5), filters.Or(filters.MessageText("Да"), filters.MessageText("Нет")))
	return rt
}

func (sh *StartHandlers) StartHandler(c *mcontext.Context) error {
	role, ok := c.State().Get("user_role")
	if ok {
		switch role {
		case "inhabitant":
			return c.Respond(maxbot.NewMessage().SetText("С возвращением!").AddKeyboard(inhabitantMenuKb))
		case "org_member":
			return c.Respond(maxbot.NewMessage().SetText("С возвращением!").AddKeyboard(orgMenuKb))
		}
	}

	if err := c.Respond(maxbot.NewMessage().SetText(helloMsg)); err != nil {
		return err
	}

	c.State().SetState(stateStart1)

	kb := model.NewKeyboard()
	kb.AddRow().AddMessage(leaveCurrent)

	user := c.Update().User
	userName := ""
	if user != nil {
		userName = user.Name
	}
	if err := c.Respond(maxbot.NewMessage().SetText(fmt.Sprintf(startMsg0, userName)).AddKeyboard(kb)); err != nil {
		return err
	}

	return nil
}

func (sh *StartHandlers) StartHandler1(c *mcontext.Context) error {
	if txt := c.Update().Message; txt != nil && txt.Body.Text != leaveCurrent {
		c.State().Set("name", txt.Body.Text)
	} else {
		name := c.Update().User.Name
		c.State().Set("name", name)
	}

	name, _ := c.State().Get("name")
	ok, err := ValidateName(name)
	if err != nil {
		return err
	}
	if !ok {
		return c.Respond(maxbot.NewMessage().SetText("Пожалуйста, укажите корректное имя"))
	}

	kb := model.NewKeyboard()
	kb.AddRow().AddMessage("Я жилец")
	c.State().SetState(stateStart2)
	return c.Respond(maxbot.NewMessage().SetText(startMsg1).AddKeyboard(kb))
}

func (sh *StartHandlers) StartHandler2Organization(c *mcontext.Context) error {
	txt := c.Update().Message.Body.Text
	org, err := sh.UseCases.AddEmployee(c.Context(), int(c.Update().UserID), txt)
	if err != nil {
		if errors.Is(err, errors2.ErrInvalidToken) {
			kb := model.NewKeyboard()
			kb.AddRow().AddMessage("Я жилец")
			msg := maxbot.NewMessage().
				SetText("Ваш ключ недействителен. Вы можете попробовать снова или воспользоваться системой как жилец").
				AddKeyboard(kb)
			return c.Respond(msg)
		}

		return err
	}
	msg := maxbot.NewMessage().
		SetText(fmt.Sprintf("Добро пожаловать в систему, %s", org)).
		AddKeyboard(menuKb)
	c.State().Clear()
	return c.Respond(msg)
}

func (sh *StartHandlers) StartHandler2Inhabitant(c *mcontext.Context) error {
	c.State().SetState(stateStart3)
	kb := model.NewKeyboard()
	kb.AddRow().AddGeoLocation("Мой адрес", false)
	kb.AddRow().AddMessage("Адрес из госуслуг")
	kb.AddRow().AddMessage("Тестовый кластер")
	msg := maxbot.NewMessage()
	msg.AddKeyboard(kb)

	name, ok := c.State().Get("name")
	if !ok {
		msg.SetText(startMsg2WithoutName)
		return c.Respond(msg)
	}

	msg.SetText(fmt.Sprintf(startMsg2WithName, name))
	return c.Respond(msg)
}

func (sh *StartHandlers) StartHandler3(c *mcontext.Context) error {
	txt := c.Update().Message
	if txt == nil {
		return fmt.Errorf("empty message")
	}

	if txt.Body.Text == "Адрес из госуслуг" {
		msg := maxbot.NewMessage().SetText("WIP: Будет добавлено позже")
		return c.Respond(msg)
	}

	var latitude float64
	var longitude float64

	if txt.Body.Text != "Тестовый кластер" {
		for _, attachment := range c.Update().Message.Body.Attachments {
			if attachment.Type == model.AttachLocation {
				latitude = attachment.Latitude
				longitude = attachment.Longitude
				break
			}
		}

		if txt := c.Update().Message; txt != nil && latitude == 0 && longitude == 0 {
			lat, long, err := sh.UseCases.ParseAddress(c, txt.Body.Text)
			if err != nil {
				return err
			}
			latitude = lat
			longitude = long
		}
	}

	c.State().Set("latitude", fmt.Sprint(latitude))
	c.State().Set("longitude", fmt.Sprint(longitude))

	houses, err := sh.UseCases.GetHouses(c, latitude, longitude)
	if err != nil {
		return err
	}

	kb := model.NewKeyboard()
	for _, house := range houses {
		kb.AddRow().AddMessage(house.Address)
	}

	msg := maxbot.NewMessage().
		SetText("Выберите свой дом").
		AddKeyboard(kb)

	c.State().SetState(stateStart4)
	return c.Respond(msg)
}

func (sh *StartHandlers) StartHandler4(c *mcontext.Context) error {
	house := c.Update().Message.Body.Text
	c.State().Set("house", house)

	name, ok := c.State().Get("name")
	if !ok {
		return errors.New("no name in state")
	}

	txt := "Вас зовут: %s\nВаш адрес: %s\nВсё верно?"
	kb := model.NewKeyboard()
	kb.AddRow().
		AddMessage("Да").
		AddMessage("Нет")
	msg := maxbot.NewMessage().
		SetText(fmt.Sprintf(txt, name, house)).
		AddKeyboard(kb)

	c.State().SetState(stateStart5)
	return c.Respond(msg)
}

func (sh *StartHandlers) StartHandler5(c *mcontext.Context) error {
	msg := maxbot.NewMessage()
	switch c.Update().Message.Body.Text {
	case "Да":
		state := c.State()
		name, ok := state.Get("name")
		if !ok {
			return errors.New("name not in state")
		}

		house, ok := state.Get("house")
		if !ok {
			return errors.New("house not in state")
		}

		if house == "По умолчанию" {
			house = "default"
		}

		inhabitant := &models.Inhabitant{
			User: models.User{
				Id:   int(c.Update().UserID),
				Name: name,
			},
			HouseAddress: house,
		}

		if err := sh.UseCases.AddInhabitant(c, inhabitant); err != nil {
			return err
		}

		msg.SetText("Вы подключены к системе. Поздравляем").
			AddKeyboard(menuKb)
		state.Clear()
		return c.Respond(msg)
	case "Нет":
		msg.SetText("Введите данные повторно. Как к вам обращаться?")
		c.State().SetState(stateStart1)
		return c.Respond(msg)
	}

	return nil
}
