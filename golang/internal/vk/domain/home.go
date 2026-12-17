package domain

// HomeView — данные для экрана «Главная».
type HomeView struct {
	FirstName   string
	Car         *Car
	Appointment *AppointmentView
}

// AppointmentView — краткая информация о ближайшей записи на ТО.
type AppointmentView struct {
	Status  string
	Display string
}

// HasCar есть ли зарегистрированное авто.
func (h HomeView) HasCar() bool {
	return h.Car != nil
}

// HasAppointment есть ли активная запись.
func (h HomeView) HasAppointment() bool {
	return h.Appointment != nil
}
