package enums

type State string

const (
	Idle        State = "idle"         //Главная
	RegisterCar State = "register_car" //Регистрация
	Blocked     State = "blocked"      //Пользователь заблокировал бота

	RegPlate   State = "reg_plate"   //Бот ждет ввода гос номера
	RegBrand   State = "reg_brand"   //Бот ждет ввода марки авто
	RegModel   State = "reg_model"   //Бот ждет ввода модели авто
	RegYear    State = "reg_year"    //Бот ждет ввода года выпуска авто
	RegMileage State = "reg_mileage" //Бот ждет ввода пробега авто

	EditPlate   State = "edit_plate"
	EditBrand   State = "edit_brand"
	EditModel   State = "edit_model"
	EditYear    State = "edit_year"
	EditMileage State = "edit_mileage"

	BookingSelectSlot State = "booking_select_slot" // Ждём ввод даты записи (ДД.ММ.ГГГГ)
	BookingWorkText   State = "booking_work_text"   // Ждём текст желаемых работ
	AdminMessageUser  State = "admin_message_user"  // Админ пишет клиенту
	AdminActWork      State = "admin_act_work"      // Ввод строк работ акта
	AdminActPart      State = "admin_act_part"      // Ввод строк запчастей
	AdminActReceipt   State = "admin_act_receipt"   // Фото чека
)

func (s State) String() string {
	return string(s)
}

// IsMain - Пользователь на главной
func (s State) IsMain() bool {
	if s == Idle {
		return true
	}
	return false
}
