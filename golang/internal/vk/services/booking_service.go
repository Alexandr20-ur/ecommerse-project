package services

import (
	"context"
	"ecommerce/internal/vk/domain"
	"ecommerce/internal/vk/enums"
	"ecommerce/internal/vk/repositories"
	"ecommerce/pkg/database"
	"ecommerce/pkg/vk/dto"
	"ecommerce/pkg/vk/helpers"
	"fmt"
	"time"

	"github.com/google/uuid"
)

const (
	bookingSlotsLimit   = 6
	bookingHorizonDays  = 14
	bookingSlotDuration = 2 * time.Hour
)

// Часы окон по умолчанию (Пн–Сб).
var defaultSlotHours = []int{10, 12, 14, 16}

type BookingService struct {
	*BaseService
	slotRepository        *repositories.SlotRepository
	appointmentRepository *repositories.AppointmentRepository
	userRepository        *repositories.UserRepository
	carRepository         *repositories.CarRepository
}

func NewBookingService(
	baseService *BaseService,
	slotRepository *repositories.SlotRepository,
	appointmentRepository *repositories.AppointmentRepository,
	userRepository *repositories.UserRepository,
	carRepository *repositories.CarRepository,
) *BookingService {
	return &BookingService{
		BaseService:           baseService,
		slotRepository:        slotRepository,
		appointmentRepository: appointmentRepository,
		userRepository:        userRepository,
		carRepository:         carRepository,
	}
}

// EnsureUpcomingSlots создаёт расписание на ближайшие дни, если окон ещё нет.
func (s *BookingService) EnsureUpcomingSlots(ctx context.Context) error {
	now := time.Now()
	var slots []domain.Slot

	for day := 0; day < bookingHorizonDays; day++ {
		date := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local).AddDate(0, 0, day)
		// Воскресенье пропускаем
		if date.Weekday() == time.Sunday {
			continue
		}

		for _, hour := range defaultSlotHours {
			start := time.Date(date.Year(), date.Month(), date.Day(), hour, 0, 0, 0, time.Local)
			if start.Before(now) {
				continue
			}

			end := start.Add(bookingSlotDuration)
			slots = append(slots, domain.Slot{
				ID:        uuid.New(),
				SlotDate:  date,
				StartTime: start,
				EndTime:   end,
				Status:    domain.SlotStatusFree,
			})
		}
	}

	return s.slotRepository.CreateMany(ctx, s.slotRepository.Pool(), slots)
}

// GetNearestFreeSlots возвращает до 6 ближайших свободных окон.
func (s *BookingService) GetNearestFreeSlots(ctx context.Context) ([]domain.Slot, error) {
	if err := s.EnsureUpcomingSlots(ctx); err != nil {
		return nil, fmt.Errorf("[GetNearestFreeSlots] ensure: %w", err)
	}

	slots, err := s.slotRepository.FindFreeUpcoming(ctx, s.slotRepository.Pool(), time.Now(), bookingSlotsLimit)
	if err != nil {
		return nil, fmt.Errorf("[GetNearestFreeSlots]: %w", err)
	}

	return slots, nil
}

// GetFreeSlotsByDate возвращает свободные окна на дату (для сегодня — только ещё не прошедшие).
func (s *BookingService) GetFreeSlotsByDate(ctx context.Context, date time.Time) ([]domain.Slot, error) {
	if err := s.EnsureUpcomingSlots(ctx); err != nil {
		return nil, fmt.Errorf("[GetFreeSlotsByDate] ensure: %w", err)
	}

	day := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.Local)
	slots, err := s.slotRepository.FindFreeByDate(ctx, s.slotRepository.Pool(), day, bookingSlotsLimit)
	if err != nil {
		return nil, fmt.Errorf("[GetFreeSlotsByDate]: %w", err)
	}

	return FilterUpcomingSlots(slots, time.Now()), nil
}

// FilterUpcomingSlots оставляет только окна, которые ещё не начались.
func FilterUpcomingSlots(slots []domain.Slot, now time.Time) []domain.Slot {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	filtered := make([]domain.Slot, 0, len(slots))
	for _, slot := range slots {
		slotDay := time.Date(slot.SlotDate.Year(), slot.SlotDate.Month(), slot.SlotDate.Day(), 0, 0, 0, 0, now.Location())
		if slotDay.After(today) {
			filtered = append(filtered, slot)
			continue
		}
		if slotDay.Equal(today) && !slot.StartTime.Before(now) {
			filtered = append(filtered, slot)
		}
	}
	return filtered
}

// EnsureSlotFree проверяет, что окно свободно (до выбора работ).
func (s *BookingService) EnsureSlotFree(ctx context.Context, slotID uuid.UUID) (*domain.Slot, error) {
	slot, err := s.slotRepository.FindByID(ctx, s.slotRepository.Pool(), slotID)
	if err != nil {
		return nil, fmt.Errorf("[EnsureSlotFree]: %w", err)
	}
	if slot == nil {
		return nil, fmt.Errorf("slot not found")
	}
	if slot.Status != domain.SlotStatusFree {
		return nil, fmt.Errorf("slot unavailable")
	}
	return slot, nil
}

// BookSlot бронирует окно за пользователем с выбранными работами.
func (s *BookingService) BookSlot(
	ctx context.Context,
	vkUserID int,
	slotID uuid.UUID,
	workType, workRequest string,
) (*domain.Slot, error) {
	user, err := s.userRepository.FindByVkID(ctx, s.userRepository.Pool(), vkUserID)
	if err != nil {
		return nil, fmt.Errorf("[BookSlot] find user: %w", err)
	}

	car, err := s.carRepository.FindByUserID(ctx, s.carRepository.Pool(), user.ID)
	if err != nil {
		return nil, fmt.Errorf("[BookSlot] find car: %w", err)
	}
	if car == nil {
		return nil, fmt.Errorf("[BookSlot] car not found")
	}

	var bookedSlot *domain.Slot
	var appointmentID uuid.UUID
	err = s.userRepository.WithTx(ctx, func(q database.Querier) error {
		slot, err := s.slotRepository.FindByID(ctx, q, slotID)
		if err != nil {
			return err
		}
		if slot == nil {
			return fmt.Errorf("slot not found")
		}
		if slot.Status != domain.SlotStatusFree {
			return fmt.Errorf("slot unavailable")
		}

		ok, err := s.slotRepository.MarkBooked(ctx, q, slotID)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("slot unavailable")
		}

		appointment := &domain.Appointment{
			SlotID:      slotID,
			CarID:       car.ID,
			UserID:      user.ID,
			Status:      domain.AppointmentStatusPending,
			WorkType:    workType,
			WorkRequest: workRequest,
		}
		if err := s.appointmentRepository.Create(ctx, q, appointment); err != nil {
			return err
		}

		if err := s.userRepository.UpdateUserState(ctx, q, vkUserID, enums.Idle); err != nil {
			return err
		}
		if err := s.userRepository.UpdateUserTempData(ctx, q, vkUserID, domain.TempData{}); err != nil {
			return err
		}

		bookedSlot = slot
		appointmentID = appointment.ID
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("[BookSlot]: %w", err)
	}

	_ = s.NotifyAdminsAboutBooking(ctx, user, car, bookedSlot, workType, workRequest, appointmentID)

	return bookedSlot, nil
}

// NotifyAdminsAboutBooking шлёт админам карточку новой записи.
func (s *BookingService) NotifyAdminsAboutBooking(
	ctx context.Context,
	client *domain.User,
	car *domain.Car,
	slot *domain.Slot,
	workType, workRequest string,
	appointmentID uuid.UUID,
) error {
	admins, err := s.userRepository.FindAdmins(ctx, s.userRepository.Pool())
	if err != nil {
		return fmt.Errorf("[NotifyAdminsAboutBooking]: %w", err)
	}

	view := domain.AdminBookingView{
		AppointmentID: appointmentID,
		Status:        domain.AppointmentStatusPending,
		WorkType:      workType,
		WorkRequest:   workRequest,
		SlotDisplay:   slot.DisplayString(),
		ClientName:    client.DisplayName(),
		ClientVkID:    client.VkID,
		CarBrand:      car.Brand,
		CarModel:      car.Model,
		LicensePlate:  car.LicensePlate,
	}

	text := "🔔 Новая запись на ТО\n\n" + view.FormatCard()
	keyboard := &dto.Keyboard{
		Inline: true,
		Buttons: [][]dto.Button{
			{
				{
					Action: dto.Action{
						Type:  "callback",
						Label: "Открыть",
						Payload: helpers.MakePayload(map[string]string{
							"action": enums.AdminOpenBooking.String(),
							"id":     appointmentID.String(),
						}),
					},
				},
			},
		},
	}

	for _, admin := range admins {
		if err := s.SendMessage(ctx, admin.VkID, admin.VkID, text, keyboard); err != nil {
			s.logger.Error(fmt.Sprintf("[NotifyAdminsAboutBooking] admin %d: %v", admin.VkID, err))
		}
	}
	return nil
}

// BuildWorksKeyboard — выбор типа работ после окна.
func (s *BookingService) BuildWorksKeyboard() *dto.Keyboard {
	return &dto.Keyboard{
		Inline: true,
		Buttons: [][]dto.Button{
			{
				{
					Action: dto.Action{
						Type:    "callback",
						Label:   "🛢 Замена масла",
						Payload: helpers.MakePayload(map[string]string{"action": enums.SelectWorkOil.String()}),
					},
				},
			},
			{
				{
					Action: dto.Action{
						Type:    "callback",
						Label:   "🔍 Первичный осмотр",
						Payload: helpers.MakePayload(map[string]string{"action": enums.SelectWorkInspection.String()}),
					},
				},
			},
			{
				{
					Action: dto.Action{
						Type:    "callback",
						Label:   "✏️ Свой текст",
						Payload: helpers.MakePayload(map[string]string{"action": enums.SelectWorkCustom.String()}),
					},
				},
			},
		},
	}
}

// BuildSlotsKeyboard собирает inline-клавиатуру: до 6 окон + «Другая дата».
func (s *BookingService) BuildSlotsKeyboard(slots []domain.Slot, withCustom bool) *dto.Keyboard {
	keyboard := &dto.Keyboard{Inline: true}

	row := make([]dto.Button, 0, 3)
	for i, slot := range slots {
		row = append(row, dto.Button{
			Action: dto.Action{
				Type:  "callback",
				Label: slot.LabelForButton(),
				Payload: helpers.MakePayload(map[string]string{
					"action": enums.BookSlot.String(),
					"id":     slot.ID.String(),
				}),
			},
		})

		if len(row) == 3 || i == len(slots)-1 {
			keyboard.Buttons = append(keyboard.Buttons, row)
			row = make([]dto.Button, 0, 3)
		}
	}

	if withCustom {
		keyboard.Buttons = append(keyboard.Buttons, []dto.Button{
			{
				Action: dto.Action{
					Type:  "callback",
					Label: "Другая дата",
					Payload: helpers.MakePayload(map[string]string{
						"action": enums.BookCustom.String(),
					}),
				},
			},
		})
	}

	return keyboard
}
