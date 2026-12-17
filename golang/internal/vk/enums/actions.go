package enums

type Action string

const (
	Register Action = "Register"
	Start    Action = "Start"
	SaveCar  Action = "SaveCar"
	EditCar  Action = "EditCar"
	ShowActs Action = "ShowActs"
	SignUp   Action = "SignUp" // Старт записи на ТО — показать окна

	BookSlot   Action = "BookSlot"   // Выбрать конкретное окно
	BookCustom Action = "BookCustom" // Ввести свою дату

	ShowHome Action = "ShowHome" // Экран «Главная»
	ShowCar  Action = "ShowCar"  // Карточка авто
)

func (a Action) String() string {
	return string(a)
}
