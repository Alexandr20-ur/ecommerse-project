package handlers

import (
	"context"
	"ecommerce/internal/vk/domain"
	"ecommerce/internal/vk/enums"
	"ecommerce/pkg/log"
	"ecommerce/pkg/vk/dto"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// bookingUserService — пользовательские операции, нужные записи на ТО.
type bookingUserService interface {
	FindUser(ctx context.Context, userID int) (*domain.User, error)
	UpdateState(ctx context.Context, vkUserID int, state enums.State) error
	SendMessage(ctx context.Context, userID, peerID int, text string, keyboard *dto.Keyboard) error
}

// bookingCarService — проверка авто перед записью.
type bookingCarService interface {
	FindCar(ctx context.Context, userID uuid.UUID) (*domain.Car, error)
}

// bookingSlotsService — окна и бронь.
type bookingSlotsService interface {
	GetNearestFreeSlots(ctx context.Context) ([]domain.Slot, error)
	GetFreeSlotsByDate(ctx context.Context, date time.Time) ([]domain.Slot, error)
	BookSlot(ctx context.Context, vkUserID int, slotID uuid.UUID) (*domain.Slot, error)
	BuildSlotsKeyboard(slots []domain.Slot, withCustom bool) *dto.Keyboard
}

type BookingHandler struct {
	logger         *log.Logger
	userService    bookingUserService
	carService     bookingCarService
	bookingService bookingSlotsService
}

func NewBookingHandler(
	logger *log.Logger,
	userService bookingUserService,
	carService bookingCarService,
	bookingService bookingSlotsService,
) *BookingHandler {
	return &BookingHandler{
		logger:         logger,
		userService:    userService,
		carService:     carService,
		bookingService: bookingService,
	}
}

// HandleSignUp — старт записи: ближайшие 6 окон + «Другая дата».
func (h *BookingHandler) HandleSignUp(ctx context.Context, event *dto.MessageEventObject) error {
	user, err := h.userService.FindUser(ctx, event.UserID)
	if err != nil {
		return fmt.Errorf("[HandleSignUp] find user: %w", err)
	}

	if _, err := h.carService.FindCar(ctx, user.ID); err != nil {
		return h.userService.SendMessage(ctx, event.UserID, event.PeerID,
			"Сначала зарегистрируйте автомобиль.", nil)
	}

	slots, err := h.bookingService.GetNearestFreeSlots(ctx)
	if err != nil {
		return fmt.Errorf("[HandleSignUp] get slots: %w", err)
	}

	if len(slots) == 0 {
		return h.userService.SendMessage(ctx, event.UserID, event.PeerID,
			"Свободных окон пока нет. Напишите нам позже или выберите другую дату.",
			h.bookingService.BuildSlotsKeyboard(nil, true))
	}

	keyboard := h.bookingService.BuildSlotsKeyboard(slots, true)
	return h.userService.SendMessage(ctx, event.UserID, event.PeerID,
		"Выберите удобное окно для записи на ТО:", keyboard)
}

// HandleBookSlot — бронь выбранного окна.
func (h *BookingHandler) HandleBookSlot(ctx context.Context, event *dto.MessageEventObject) error {
	if event.Payload.ID == "" {
		return h.userService.SendMessage(ctx, event.UserID, event.PeerID,
			"Не удалось определить окно. Попробуйте ещё раз.", nil)
	}

	slotID, err := uuid.Parse(event.Payload.ID)
	if err != nil {
		return h.userService.SendMessage(ctx, event.UserID, event.PeerID,
			"Некорректное окно. Откройте запись заново.", nil)
	}

	slot, err := h.bookingService.BookSlot(ctx, event.UserID, slotID)
	if err != nil {
		if strings.Contains(err.Error(), "slot unavailable") || strings.Contains(err.Error(), "slot not found") {
			slots, slotsErr := h.bookingService.GetNearestFreeSlots(ctx)
			if slotsErr != nil {
				return fmt.Errorf("[HandleBookSlot] refresh slots: %w", slotsErr)
			}
			return h.userService.SendMessage(ctx, event.UserID, event.PeerID,
				"Это окно уже занято. Выберите другое:",
				h.bookingService.BuildSlotsKeyboard(slots, true))
		}
		return fmt.Errorf("[HandleBookSlot]: %w", err)
	}

	return h.userService.SendMessage(ctx, event.UserID, event.PeerID,
		fmt.Sprintf("Вы записаны на ТО: %s.\nМы ждём вас!", slot.DisplayString()), nil)
}

// HandleBookCustom — переход к вводу своей даты.
func (h *BookingHandler) HandleBookCustom(ctx context.Context, event *dto.MessageEventObject) error {
	user, err := h.userService.FindUser(ctx, event.UserID)
	if err != nil {
		return fmt.Errorf("[HandleBookCustom] find user: %w", err)
	}

	if err := h.userService.UpdateState(ctx, user.VkID, enums.BookingSelectSlot); err != nil {
		return fmt.Errorf("[HandleBookCustom] update state: %w", err)
	}

	return h.userService.SendMessage(ctx, event.UserID, event.PeerID,
		"Введите дату в формате ДД.ММ.ГГГГ (например 20.12.2026):", nil)
}

// HandleBookingSelectSlot — пользователь ввёл дату текстом, показываем окна на этот день.
func (h *BookingHandler) HandleBookingSelectSlot(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	date, err := parseBookingDate(msg.Text)
	if err != nil {
		return h.userService.SendMessage(ctx, msg.FromID, msg.PeerID,
			"Не понял дату. Введите в формате ДД.ММ.ГГГГ, например 20.12.2026:", nil)
	}

	today := time.Now()
	dayStart := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.Local)
	if date.Before(dayStart) {
		return h.userService.SendMessage(ctx, msg.FromID, msg.PeerID,
			"Дата уже в прошлом. Введите сегодняшнюю или будущую дату:", nil)
	}

	slots, err := h.bookingService.GetFreeSlotsByDate(ctx, date)
	if err != nil {
		return fmt.Errorf("[HandleBookingSelectSlot] get slots: %w", err)
	}

	if len(slots) == 0 {
		return h.userService.SendMessage(ctx, msg.FromID, msg.PeerID,
			fmt.Sprintf("На %s свободных окон нет. Введите другую дату или нажмите «Запись на ТО» на карточке авто.",
				date.Format("02.01.2006")), nil)
	}

	if err := h.userService.UpdateState(ctx, user.VkID, enums.Idle); err != nil {
		return fmt.Errorf("[HandleBookingSelectSlot] update state: %w", err)
	}

	keyboard := h.bookingService.BuildSlotsKeyboard(slots, true)
	return h.userService.SendMessage(ctx, msg.FromID, msg.PeerID,
		fmt.Sprintf("Свободные окна на %s:", date.Format("02.01.2006")), keyboard)
}

func parseBookingDate(raw string) (time.Time, error) {
	text := strings.TrimSpace(raw)
	formats := []string{"02.01.2006", "2.1.2006", "02.01.06", "2.1.06"}
	for _, layout := range formats {
		if t, err := time.ParseInLocation(layout, text, time.Local); err == nil {
			return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local), nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid date")
}
