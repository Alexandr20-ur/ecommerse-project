package vk

import (
	"ecommerce/internal/vk/enums"
	"ecommerce/internal/vk/handlers"
	"testing"
)

func TestProcessor_ActionHandlersRegistered(t *testing.T) {
	p := &Processor{
		carHandler:     &handlers.CarHandler{},
		bookingHandler: &handlers.BookingHandler{},
	}

	actions := p.actionHandlers()
	p.userHandler = &handlers.UserHandler{}
	required := []enums.Action{
		enums.Register,
		enums.SaveCar,
		enums.ShowCar,
		enums.SignUp,
		enums.BookSlot,
		enums.BookCustom,
		enums.ShowHome,
		enums.ShowActs,
	}

	for _, action := range required {
		if _, ok := actions[action]; !ok {
			t.Errorf("missing action handler: %s", action)
		}
	}
}

func TestProcessor_StateHandlersIncludeBooking(t *testing.T) {
	p := &Processor{
		bookingHandler: &handlers.BookingHandler{},
	}

	states := p.stateHandlers()
	if _, ok := states[enums.BookingSelectSlot]; !ok {
		t.Fatal("missing BookingSelectSlot state handler")
	}
}
