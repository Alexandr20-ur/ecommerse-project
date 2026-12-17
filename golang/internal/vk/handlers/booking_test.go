package handlers

import (
	"context"
	"ecommerce/internal/vk/domain"
	"ecommerce/internal/vk/enums"
	"ecommerce/pkg/log"
	"ecommerce/pkg/vk/dto"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

type fakeUserService struct {
	user         *domain.User
	findErr      error
	updateStates []enums.State
	tmpUpdates   []domain.TempData
	messages     []sentMessage
}

type sentMessage struct {
	userID, peerID int
	text           string
	hasKeyboard    bool
}

func (f *fakeUserService) FindUser(ctx context.Context, userID int) (*domain.User, error) {
	if f.findErr != nil {
		return nil, f.findErr
	}
	if f.user == nil {
		return &domain.User{VkID: userID, TempData: domain.TempData{}}, nil
	}
	return f.user, nil
}

func (f *fakeUserService) UpdateState(ctx context.Context, vkUserID int, state enums.State) error {
	f.updateStates = append(f.updateStates, state)
	return nil
}

func (f *fakeUserService) UpdateTmpData(ctx context.Context, vkUserID int, data domain.TempData) error {
	f.tmpUpdates = append(f.tmpUpdates, data)
	if f.user != nil {
		f.user.TempData = data
	}
	return nil
}

func (f *fakeUserService) SendMessage(ctx context.Context, userID, peerID int, text string, keyboard *dto.Keyboard) error {
	f.messages = append(f.messages, sentMessage{
		userID:      userID,
		peerID:      peerID,
		text:        text,
		hasKeyboard: keyboard != nil,
	})
	return nil
}

type fakeCarService struct {
	car *domain.Car
	err error
}

func (f *fakeCarService) FindCar(ctx context.Context, userID uuid.UUID) (*domain.Car, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.car, nil
}

type fakeBookingService struct {
	nearest         []domain.Slot
	nearestErr      error
	byDate          []domain.Slot
	byDateErr       error
	ensureSlot      *domain.Slot
	ensureErr       error
	booked          *domain.Slot
	bookErr         error
	lastWorkType    string
	lastWorkRequest string
	lastWithCustom  bool
	worksKBCalls    int
}

type fakeHomeService struct {
	homeCalls int
}

func (f *fakeHomeService) SendHome(ctx context.Context, vkUserID, peerID int) error {
	f.homeCalls++
	return nil
}

func (f *fakeBookingService) GetNearestFreeSlots(ctx context.Context) ([]domain.Slot, error) {
	return f.nearest, f.nearestErr
}

func (f *fakeBookingService) GetFreeSlotsByDate(ctx context.Context, date time.Time) ([]domain.Slot, error) {
	return f.byDate, f.byDateErr
}

func (f *fakeBookingService) EnsureSlotFree(ctx context.Context, slotID uuid.UUID) (*domain.Slot, error) {
	if f.ensureErr != nil {
		return nil, f.ensureErr
	}
	if f.ensureSlot != nil {
		return f.ensureSlot, nil
	}
	return &domain.Slot{ID: slotID, SlotDate: time.Now(), StartTime: time.Now()}, nil
}

func (f *fakeBookingService) BookSlot(
	ctx context.Context,
	vkUserID int,
	slotID uuid.UUID,
	workType, workRequest string,
) (*domain.Slot, error) {
	f.lastWorkType = workType
	f.lastWorkRequest = workRequest
	return f.booked, f.bookErr
}

func (f *fakeBookingService) BuildSlotsKeyboard(slots []domain.Slot, withCustom bool) *dto.Keyboard {
	f.lastWithCustom = withCustom
	return &dto.Keyboard{Inline: true}
}

func (f *fakeBookingService) BuildWorksKeyboard() *dto.Keyboard {
	f.worksKBCalls++
	return &dto.Keyboard{Inline: true}
}

func testBookingLogger(t *testing.T) *log.Logger {
	t.Helper()
	logger, err := log.New("booking_test.log")
	if err != nil {
		t.Fatal(err)
	}
	return logger
}

func newBookingHandlerForTest(
	t *testing.T,
	users *fakeUserService,
	cars *fakeCarService,
	booking *fakeBookingService,
	home *fakeHomeService,
) *BookingHandler {
	t.Helper()
	if home == nil {
		home = &fakeHomeService{}
	}
	return NewBookingHandler(testBookingLogger(t), users, cars, booking, home)
}

func TestParseBookingDate(t *testing.T) {
	tests := []struct {
		in      string
		wantDay int
		wantErr bool
	}{
		{"20.12.2026", 20, false},
		{" 2.1.2026 ", 2, false},
		{"20.12.26", 20, false},
		{"abc", 0, true},
		{"2026-12-20", 0, true},
	}

	for _, tt := range tests {
		got, err := parseBookingDate(tt.in)
		if tt.wantErr {
			if err == nil {
				t.Fatalf("%q: expected error", tt.in)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%q: %v", tt.in, err)
		}
		if got.Day() != tt.wantDay {
			t.Fatalf("%q: day = %d, want %d", tt.in, got.Day(), tt.wantDay)
		}
	}
}

func TestHandleSignUp_NoCar(t *testing.T) {
	users := &fakeUserService{user: &domain.User{ID: uuid.New(), VkID: 42}}
	cars := &fakeCarService{err: errors.New("not found")}
	booking := &fakeBookingService{}
	h := newBookingHandlerForTest(t, users, cars, booking, nil)

	err := h.HandleSignUp(context.Background(), &dto.MessageEventObject{UserID: 42, PeerID: 42})
	if err != nil {
		t.Fatal(err)
	}
	if len(users.messages) != 1 || !strings.Contains(users.messages[0].text, "зарегистрируйте автомобиль") {
		t.Fatalf("unexpected messages: %+v", users.messages)
	}
}

func TestHandleSignUp_ShowsSlots(t *testing.T) {
	users := &fakeUserService{user: &domain.User{ID: uuid.New(), VkID: 42}}
	cars := &fakeCarService{car: &domain.Car{ID: uuid.New()}}
	booking := &fakeBookingService{
		nearest: []domain.Slot{{ID: uuid.New(), SlotDate: time.Now(), StartTime: time.Now().Add(time.Hour)}},
	}
	h := newBookingHandlerForTest(t, users, cars, booking, nil)

	err := h.HandleSignUp(context.Background(), &dto.MessageEventObject{UserID: 42, PeerID: 42})
	if err != nil {
		t.Fatal(err)
	}
	if len(users.messages) != 1 {
		t.Fatalf("messages = %d, want 1", len(users.messages))
	}
	if !strings.Contains(users.messages[0].text, "Выберите удобное окно") {
		t.Fatalf("text = %q", users.messages[0].text)
	}
	if !users.messages[0].hasKeyboard || !booking.lastWithCustom {
		t.Fatal("expected keyboard with custom option")
	}
}

func TestHandleBookSlot_EmptyID(t *testing.T) {
	users := &fakeUserService{}
	h := newBookingHandlerForTest(t, users, &fakeCarService{}, &fakeBookingService{}, nil)

	err := h.HandleBookSlot(context.Background(), &dto.MessageEventObject{
		UserID: 1, PeerID: 1, Payload: dto.Payload{Action: enums.BookSlot},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(users.messages[0].text, "Не удалось определить окно") {
		t.Fatalf("text = %q", users.messages[0].text)
	}
}

func TestHandleBookSlot_Unavailable(t *testing.T) {
	users := &fakeUserService{user: &domain.User{VkID: 1, TempData: domain.TempData{}}}
	booking := &fakeBookingService{
		ensureErr: errors.New("slot unavailable"),
		nearest:   []domain.Slot{{ID: uuid.New()}},
	}
	h := newBookingHandlerForTest(t, users, &fakeCarService{}, booking, nil)
	slotID := uuid.New()

	err := h.HandleBookSlot(context.Background(), &dto.MessageEventObject{
		UserID: 1, PeerID: 1,
		Payload: dto.Payload{Action: enums.BookSlot, ID: slotID.String()},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(users.messages[0].text, "уже занято") {
		t.Fatalf("text = %q", users.messages[0].text)
	}
}

func TestHandleBookSlot_AsksForWorks(t *testing.T) {
	slotID := uuid.New()
	users := &fakeUserService{user: &domain.User{VkID: 1, TempData: domain.TempData{}}}
	home := &fakeHomeService{}
	slot := &domain.Slot{
		ID:        slotID,
		SlotDate:  time.Date(2026, 12, 20, 0, 0, 0, 0, time.Local),
		StartTime: time.Date(2026, 12, 20, 10, 0, 0, 0, time.Local),
	}
	booking := &fakeBookingService{ensureSlot: slot}
	h := newBookingHandlerForTest(t, users, &fakeCarService{}, booking, home)

	err := h.HandleBookSlot(context.Background(), &dto.MessageEventObject{
		UserID: 1, PeerID: 1,
		Payload: dto.Payload{Action: enums.BookSlot, ID: slotID.String()},
	})
	if err != nil {
		t.Fatal(err)
	}
	if home.homeCalls != 0 {
		t.Fatalf("SendHome calls = %d, want 0 before works", home.homeCalls)
	}
	if booking.worksKBCalls != 1 {
		t.Fatalf("works keyboard calls = %d", booking.worksKBCalls)
	}
	if len(users.tmpUpdates) != 1 || users.tmpUpdates[0].Get(domain.TempBookingSlotID) != slotID.String() {
		t.Fatalf("temp = %+v", users.tmpUpdates)
	}
	if !strings.Contains(users.messages[0].text, "Какие работы нужны") {
		t.Fatalf("text = %q", users.messages[0].text)
	}
}

func TestHandleSelectWorkOil_BooksWithWork(t *testing.T) {
	slotID := uuid.New()
	users := &fakeUserService{user: &domain.User{
		VkID:     1,
		TempData: domain.TempData{domain.TempBookingSlotID: slotID.String()},
	}}
	home := &fakeHomeService{}
	booking := &fakeBookingService{booked: &domain.Slot{ID: slotID}}
	h := newBookingHandlerForTest(t, users, &fakeCarService{}, booking, home)

	err := h.HandleSelectWorkOil(context.Background(), &dto.MessageEventObject{UserID: 1, PeerID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if booking.lastWorkType != domain.WorkTypeOil {
		t.Fatalf("workType = %q", booking.lastWorkType)
	}
	if home.homeCalls != 1 {
		t.Fatalf("SendHome = %d", home.homeCalls)
	}
}

func TestHandleSelectWorkCustom_SetsState(t *testing.T) {
	users := &fakeUserService{user: &domain.User{
		VkID:     7,
		TempData: domain.TempData{domain.TempBookingSlotID: uuid.New().String()},
	}}
	h := newBookingHandlerForTest(t, users, &fakeCarService{}, &fakeBookingService{}, nil)

	err := h.HandleSelectWorkCustom(context.Background(), &dto.MessageEventObject{UserID: 7, PeerID: 7})
	if err != nil {
		t.Fatal(err)
	}
	if len(users.updateStates) != 1 || users.updateStates[0] != enums.BookingWorkText {
		t.Fatalf("states = %+v", users.updateStates)
	}
}

func TestHandleBookingWorkText_Completes(t *testing.T) {
	slotID := uuid.New()
	users := &fakeUserService{user: &domain.User{
		VkID:     3,
		TempData: domain.TempData{domain.TempBookingSlotID: slotID.String()},
	}}
	home := &fakeHomeService{}
	booking := &fakeBookingService{booked: &domain.Slot{ID: slotID}}
	h := newBookingHandlerForTest(t, users, &fakeCarService{}, booking, home)

	err := h.HandleBookingWorkText(context.Background(), &dto.MessageDetails{
		FromID: 3, PeerID: 3, Text: "Замена колодок",
	}, users.user)
	if err != nil {
		t.Fatal(err)
	}
	if booking.lastWorkType != domain.WorkTypeCustom || booking.lastWorkRequest != "Замена колодок" {
		t.Fatalf("work = %q %q", booking.lastWorkType, booking.lastWorkRequest)
	}
	if home.homeCalls != 1 {
		t.Fatalf("SendHome = %d", home.homeCalls)
	}
}

func TestHandleBookCustom(t *testing.T) {
	users := &fakeUserService{user: &domain.User{ID: uuid.New(), VkID: 7}}
	h := newBookingHandlerForTest(t, users, &fakeCarService{}, &fakeBookingService{}, nil)

	err := h.HandleBookCustom(context.Background(), &dto.MessageEventObject{UserID: 7, PeerID: 7})
	if err != nil {
		t.Fatal(err)
	}
	if len(users.updateStates) != 1 || users.updateStates[0] != enums.BookingSelectSlot {
		t.Fatalf("states = %+v", users.updateStates)
	}
	if !strings.Contains(users.messages[0].text, "ДД.ММ.ГГГГ") {
		t.Fatalf("text = %q", users.messages[0].text)
	}
}

func TestHandleBookingSelectSlot_InvalidDate(t *testing.T) {
	users := &fakeUserService{}
	h := newBookingHandlerForTest(t, users, &fakeCarService{}, &fakeBookingService{}, nil)
	user := &domain.User{VkID: 1}

	err := h.HandleBookingSelectSlot(context.Background(), &dto.MessageDetails{
		FromID: 1, PeerID: 1, Text: "not-a-date",
	}, user)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(users.messages[0].text, "Не понял дату") {
		t.Fatalf("text = %q", users.messages[0].text)
	}
}

func TestHandleBookingSelectSlot_PastDate(t *testing.T) {
	users := &fakeUserService{}
	h := newBookingHandlerForTest(t, users, &fakeCarService{}, &fakeBookingService{}, nil)
	user := &domain.User{VkID: 1}

	err := h.HandleBookingSelectSlot(context.Background(), &dto.MessageDetails{
		FromID: 1, PeerID: 1, Text: "01.01.2020",
	}, user)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(users.messages[0].text, "в прошлом") {
		t.Fatalf("text = %q", users.messages[0].text)
	}
}

func TestHandleBookingSelectSlot_ShowsDaySlots(t *testing.T) {
	users := &fakeUserService{}
	booking := &fakeBookingService{
		byDate: []domain.Slot{{ID: uuid.New()}},
	}
	h := newBookingHandlerForTest(t, users, &fakeCarService{}, booking, nil)
	user := &domain.User{VkID: 5}

	future := time.Now().AddDate(0, 0, 3).Format("02.01.2006")
	err := h.HandleBookingSelectSlot(context.Background(), &dto.MessageDetails{
		FromID: 5, PeerID: 5, Text: future,
	}, user)
	if err != nil {
		t.Fatal(err)
	}
	if len(users.updateStates) != 1 || users.updateStates[0] != enums.Idle {
		t.Fatalf("states = %+v, want Idle", users.updateStates)
	}
	if !strings.Contains(users.messages[0].text, "Свободные окна") {
		t.Fatalf("text = %q", users.messages[0].text)
	}
	if !users.messages[0].hasKeyboard {
		t.Fatal("expected keyboard")
	}
}
