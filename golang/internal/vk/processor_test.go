package vk

import (
	"context"
	"ecommerce/internal/vk/domain"
	"ecommerce/internal/vk/enums"
	"ecommerce/internal/vk/handlers"
	"ecommerce/pkg/vk/dto"
	"strings"
	"testing"
)

type stubProcessorUser struct {
	user     *domain.User
	messages []string
}

func (s *stubProcessorUser) FindUser(ctx context.Context, userID int) (*domain.User, error) {
	return s.user, nil
}

func (s *stubProcessorUser) UpdateState(ctx context.Context, vkUserID int, state enums.State) error {
	return nil
}

func (s *stubProcessorUser) SendMessage(ctx context.Context, userID, peerID int, text string, keyboard *dto.Keyboard) error {
	s.messages = append(s.messages, text)
	return nil
}

func (s *stubProcessorUser) SendMessageEventAnswer(
	ctx context.Context, eventID string, userID, peerID int, data *dto.EventData,
) error {
	return nil
}

func TestProcessor_ActionHandlersRegistered(t *testing.T) {
	p := &Processor{
		carHandler:     &handlers.CarHandler{},
		bookingHandler: &handlers.BookingHandler{},
		adminHandler:   &handlers.AdminHandler{},
	}

	p.userHandler = &handlers.UserHandler{}
	actions := p.actionHandlers()
	required := []enums.Action{
		enums.Register,
		enums.SaveCar,
		enums.ShowCar,
		enums.SignUp,
		enums.BookSlot,
		enums.BookCustom,
		enums.SelectWorkOil,
		enums.SelectWorkInspection,
		enums.SelectWorkCustom,
		enums.ShowHome,
		enums.ShowActs,
		enums.DownloadActPDF,
		enums.AdminBookingsToday,
		enums.AdminBookingsUpcoming,
		enums.AdminFreeSlots,
		enums.AdminOpenBooking,
		enums.AdminConfirm,
		enums.AdminCancel,
		enums.AdminMessage,
		enums.AdminComplete,
		enums.AdminActDoneWorks,
		enums.AdminActDoneParts,
		enums.AdminActSkipParts,
		enums.AdminActSkipReceipt,
	}

	for _, action := range required {
		if _, ok := actions[action]; !ok {
			t.Errorf("missing action handler: %s", action)
		}
	}
}

func TestProcessor_StateHandlersRoutedToEntities(t *testing.T) {
	p := &Processor{
		userHandler:    &handlers.UserHandler{},
		carHandler:     &handlers.CarHandler{},
		bookingHandler: &handlers.BookingHandler{},
		adminHandler:   &handlers.AdminHandler{},
	}

	states := p.stateHandlers()
	required := []enums.State{
		enums.Idle,
		enums.RegPlate,
		enums.RegBrand,
		enums.RegModel,
		enums.RegYear,
		enums.RegMileage,
		enums.EditPlate,
		enums.BookingSelectSlot,
		enums.BookingWorkText,
		enums.AdminMessageUser,
		enums.AdminActWork,
		enums.AdminActPart,
		enums.AdminActReceipt,
	}

	for _, state := range required {
		if _, ok := states[state]; !ok {
			t.Errorf("missing state handler: %s", state)
		}
	}
}

func TestProcessor_RequireAdmin_RejectsClient(t *testing.T) {
	stub := &stubProcessorUser{user: &domain.User{VkID: 1, Role: domain.RoleClient}}
	p := &Processor{userService: stub}

	called := false
	h := p.requireAdmin(func(ctx context.Context, event *dto.MessageEventObject) error {
		called = true
		return nil
	})

	err := h(context.Background(), &dto.MessageEventObject{UserID: 1, PeerID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if called {
		t.Fatal("admin handler must not run for client")
	}
	if len(stub.messages) != 1 || !strings.Contains(stub.messages[0], "Недостаточно прав") {
		t.Fatalf("messages = %+v", stub.messages)
	}
}

func TestProcessor_RequireAdmin_AllowsAdmin(t *testing.T) {
	stub := &stubProcessorUser{user: &domain.User{VkID: 2, Role: domain.RoleAdmin}}
	p := &Processor{userService: stub}

	called := false
	h := p.requireAdmin(func(ctx context.Context, event *dto.MessageEventObject) error {
		called = true
		return nil
	})

	err := h(context.Background(), &dto.MessageEventObject{UserID: 2, PeerID: 2})
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("admin handler must run")
	}
}

func TestAction_IsAdminAction(t *testing.T) {
	if !enums.AdminConfirm.IsAdminAction() {
		t.Fatal("AdminConfirm must be admin action")
	}
	if enums.BookSlot.IsAdminAction() {
		t.Fatal("BookSlot must not be admin action")
	}
}
