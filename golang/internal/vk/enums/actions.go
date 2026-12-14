package enums

type Action string

const (
	Register Action = "Register"
	Start    Action = "Start"
	SaveCar  Action = "SaveCar"
	EditCar  Action = "EditCar"
	ShowActs Action = "ShowActs"
	SignUp   Action = "SignUp" // Записаться
)

func (a Action) String() string {
	return string(a)
}
