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

	SelectWorkOil        Action = "SelectWorkOil"
	SelectWorkInspection Action = "SelectWorkInspection"
	SelectWorkCustom     Action = "SelectWorkCustom"

	ShowHome Action = "ShowHome" // Экран «Главная»
	ShowCar  Action = "ShowCar"  // Карточка авто

	AdminBookingsToday    Action = "AdminBookingsToday"
	AdminBookingsUpcoming Action = "AdminBookingsUpcoming"
	AdminFreeSlots        Action = "AdminFreeSlots"
	AdminOpenBooking      Action = "AdminOpenBooking"
	AdminConfirm          Action = "AdminConfirm"
	AdminCancel           Action = "AdminCancel"
	AdminMessage          Action = "AdminMessage"
	AdminComplete         Action = "AdminComplete"
	AdminActDoneWorks     Action = "AdminActDoneWorks"
	AdminActDoneParts     Action = "AdminActDoneParts"
	AdminActSkipParts     Action = "AdminActSkipParts"
	AdminActSkipReceipt   Action = "AdminActSkipReceipt"
	DownloadActPDF        Action = "DownloadActPDF"
)

func (a Action) String() string {
	return string(a)
}

// IsAdminAction — действия только для role=admin.
func (a Action) IsAdminAction() bool {
	switch a {
	case AdminBookingsToday, AdminBookingsUpcoming, AdminFreeSlots,
		AdminOpenBooking, AdminConfirm, AdminCancel, AdminMessage,
		AdminComplete, AdminActDoneWorks, AdminActDoneParts,
		AdminActSkipParts, AdminActSkipReceipt:
		return true
	default:
		return false
	}
}
