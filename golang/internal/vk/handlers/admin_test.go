package handlers

import (
	"context"
	"ecommerce/internal/vk/domain"
	"ecommerce/internal/vk/enums"
	"ecommerce/pkg/log"
	"ecommerce/pkg/vk/dto"
	"strings"
	"testing"

	"github.com/google/uuid"
)

type fakeAdminBookings struct {
	today      []domain.AdminBookingView
	upcoming   []domain.AdminBookingView
	booking    *domain.AdminBookingView
	freeSlots  []domain.Slot
	confirmID  uuid.UUID
	cancelID   uuid.UUID
	confirmed  *domain.AdminBookingView
	canceled   *domain.AdminBookingView
}

func (f *fakeAdminBookings) ListToday(ctx context.Context) ([]domain.AdminBookingView, error) {
	return f.today, nil
}
func (f *fakeAdminBookings) ListUpcoming(ctx context.Context) ([]domain.AdminBookingView, error) {
	return f.upcoming, nil
}
func (f *fakeAdminBookings) GetBooking(ctx context.Context, id uuid.UUID) (*domain.AdminBookingView, error) {
	if f.booking != nil && f.booking.AppointmentID == id {
		return f.booking, nil
	}
	return f.booking, nil
}
func (f *fakeAdminBookings) ConfirmBooking(ctx context.Context, id uuid.UUID) (*domain.AdminBookingView, error) {
	f.confirmID = id
	return f.confirmed, nil
}
func (f *fakeAdminBookings) CancelBooking(ctx context.Context, id uuid.UUID) (*domain.AdminBookingView, error) {
	f.cancelID = id
	return f.canceled, nil
}
func (f *fakeAdminBookings) FreeSlotsToday(ctx context.Context) ([]domain.Slot, error) {
	return f.freeSlots, nil
}
func (f *fakeAdminBookings) BuildAdminKeyboard() *dto.Keyboard {
	return &dto.Keyboard{Inline: true}
}
func (f *fakeAdminBookings) BuildBookingActionsKeyboard(appointmentID uuid.UUID, status string) *dto.Keyboard {
	return &dto.Keyboard{Inline: true}
}
func (f *fakeAdminBookings) BuildBookingsListKeyboard(bookings []domain.AdminBookingView) *dto.Keyboard {
	return &dto.Keyboard{Inline: true}
}
func (f *fakeAdminBookings) BuildActWorksKeyboard() *dto.Keyboard {
	return &dto.Keyboard{Inline: true}
}
func (f *fakeAdminBookings) BuildActPartsKeyboard() *dto.Keyboard {
	return &dto.Keyboard{Inline: true}
}
func (f *fakeAdminBookings) BuildActReceiptKeyboard() *dto.Keyboard {
	return &dto.Keyboard{Inline: true}
}

type fakeActCompleter struct {
	lastWorks []domain.DraftItem
	act       *domain.Act
	err       error
}

func (f *fakeActCompleter) CompleteAppointment(
	ctx context.Context,
	appointmentID uuid.UUID,
	works, parts []domain.DraftItem,
	receiptJPEG []byte,
) (*domain.Act, error) {
	f.lastWorks = works
	if f.err != nil {
		return nil, f.err
	}
	if f.act != nil {
		return f.act, nil
	}
	return &domain.Act{ActNumber: "А-2026-1", TotalAmount: 100}, nil
}

type fakeDownloader struct{}

func (f *fakeDownloader) DownloadURL(ctx context.Context, fileURL string) ([]byte, error) {
	return []byte("jpeg"), nil
}

func testAdminLogger(t *testing.T) *log.Logger {
	t.Helper()
	logger, err := log.New("admin_test.log")
	if err != nil {
		t.Fatal(err)
	}
	return logger
}

func newAdminHandlerForTest(t *testing.T, users *fakeUserService, admin *fakeAdminBookings) *AdminHandler {
	t.Helper()
	return NewAdminHandler(testAdminLogger(t), users, admin, &fakeActCompleter{}, &fakeDownloader{})
}

func TestAdminHandleBookingsToday_Empty(t *testing.T) {
	users := &fakeUserService{user: &domain.User{VkID: 1, Role: domain.RoleAdmin}}
	admin := &fakeAdminBookings{}
	h := newAdminHandlerForTest(t, users, admin)

	err := h.HandleBookingsToday(context.Background(), &dto.MessageEventObject{UserID: 1, PeerID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(users.messages[0].text, "пусто") {
		t.Fatalf("text = %q", users.messages[0].text)
	}
}

func TestAdminHandleOpenBooking(t *testing.T) {
	id := uuid.New()
	users := &fakeUserService{user: &domain.User{VkID: 1, Role: domain.RoleAdmin, TempData: domain.TempData{}}}
	admin := &fakeAdminBookings{booking: &domain.AdminBookingView{
		AppointmentID: id,
		SlotDisplay:   "20.12.2026 в 10:00",
		ClientName:    "Иван",
		CarBrand:      "Kia",
		CarModel:      "Sorento",
		LicensePlate:  "C029MC18",
		WorkType:      domain.WorkTypeOil,
		Status:        domain.AppointmentStatusPending,
	}}
	h := newAdminHandlerForTest(t, users, admin)

	err := h.HandleOpenBooking(context.Background(), &dto.MessageEventObject{
		UserID: 1, PeerID: 1,
		Payload: dto.Payload{ID: id.String()},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(users.messages[0].text, "Kia Sorento") {
		t.Fatalf("text = %q", users.messages[0].text)
	}
	if !users.messages[0].hasKeyboard {
		t.Fatal("expected actions keyboard")
	}
}

func TestAdminHandleMessage_SetsState(t *testing.T) {
	id := uuid.New()
	users := &fakeUserService{user: &domain.User{
		VkID: 10, Role: domain.RoleAdmin, TempData: domain.TempData{},
	}}
	admin := &fakeAdminBookings{booking: &domain.AdminBookingView{
		AppointmentID: id,
		ClientName:    "Клиент",
		ClientVkID:    99,
	}}
	h := newAdminHandlerForTest(t, users, admin)

	err := h.HandleMessage(context.Background(), &dto.MessageEventObject{
		UserID: 10, PeerID: 10,
		Payload: dto.Payload{ID: id.String()},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(users.updateStates) != 1 || users.updateStates[0] != enums.AdminMessageUser {
		t.Fatalf("states = %+v", users.updateStates)
	}
	if users.user.TempData.Get(domain.TempAdminMessageVkID) != "99" {
		t.Fatalf("temp vk id = %q", users.user.TempData.Get(domain.TempAdminMessageVkID))
	}
}
