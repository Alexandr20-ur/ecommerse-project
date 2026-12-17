package domain

import "testing"

func TestHomeView_Flags(t *testing.T) {
	view := HomeView{}
	if view.HasCar() || view.HasAppointment() {
		t.Fatal("empty view must have no car/appointment")
	}

	view.Car = &Car{Brand: "Kia"}
	if !view.HasCar() {
		t.Fatal("expected HasCar")
	}

	view.Appointment = &AppointmentView{Display: "20.12.2026 в 10:00"}
	if !view.HasAppointment() {
		t.Fatal("expected HasAppointment")
	}
}
