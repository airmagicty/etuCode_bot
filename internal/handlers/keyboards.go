package handlers

import (
	"github.com/max-messenger/max-bot-api-client-go/v2/model"
)

var (
	menuKb                = model.NewKeyboard()
	inhabitantMenuKb      = model.NewKeyboard()
	orgMenuKb             = model.NewKeyboard()
	orgMeKb               = model.NewKeyboard()
	addClusterAddressesKb = model.NewKeyboard()
	geoKb                 = model.NewKeyboard()
	confirmKb             = model.NewKeyboard()
	orgPriorityKb         = model.NewKeyboard()
)

func init() {
	menuKb.AddRow().AddMessage("Меню")

	inhabitantMenuKb.AddRow().AddMessage("Мои данные")
	inhabitantMenuKb.AddRow().AddMessage("Данные моего жк")
	inhabitantMenuKb.AddRow().AddMessage("Настройки уведомлений")
	inhabitantMenuKb.AddRow().AddMessage("Создать объявление")
	inhabitantMenuKb.AddRow().AddMessage("Создать заявку")
	inhabitantMenuKb.AddRow().AddMessage("Просмотреть аналитику")

	orgMenuKb.AddRow().AddMessage("Мои данные")
	orgMenuKb.AddRow().AddMessage("Просмотреть аналитику")
	orgMenuKb.AddRow().AddMessage("Создать уведомление")
	orgMenuKb.AddRow().AddMessage("Просмотреть заявки")

	orgMeKb.AddRow().AddMessage("Изменить имя")
	orgMeKb.AddRow().AddMessage("Активировать")
	orgMeKb.AddRow().AddMessage("Деактивировать")
	orgMeKb.AddRow().AddMessage("Создать кластер")
	orgMeKb.AddRow().AddMessage("Назад")

	addClusterAddressesKb.AddRow().AddMessage("Отправить адреса")
	addClusterAddressesKb.AddRow().AddMessage("Отправить файл с адресами")
	addClusterAddressesKb.AddRow().AddMessage("Отправить геолокацию")
	addClusterAddressesKb.AddRow().AddMessage("Назад")

	geoKb.AddRow().AddGeoLocation("Геолокация дома", false)
	geoKb.AddRow().AddMessage("Закончить")

	confirmKb.AddRow().AddMessage("Подтвердить")
	confirmKb.AddRow().AddMessage("Отмена")

	orgPriorityKb.AddRow().
		AddMessage("3").
		AddMessage("4").
		AddMessage("5")
}
