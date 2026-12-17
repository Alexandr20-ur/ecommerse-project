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

const adminUpcomingLimit = 10

type AdminService struct {
	*BaseService
	appointmentRepository *repositories.AppointmentRepository
	slotRepository        *repositories.SlotRepository
	userRepository        *repositories.UserRepository
}

func NewAdminService(
	baseService *BaseService,
	appointmentRepository *repositories.AppointmentRepository,
	slotRepository *repositories.SlotRepository,
	userRepository *repositories.UserRepository,
) *AdminService {
	return &AdminService{
		BaseService:           baseService,
		appointmentRepository: appointmentRepository,
		slotRepository:        slotRepository,
		userRepository:        userRepository,
	}
}

// BuildAdminKeyboard — меню админа на главной.
func (s *AdminService) BuildAdminKeyboard() *dto.Keyboard {
	return &dto.Keyboard{
		Inline: true,
		Buttons: [][]dto.Button{
			{
				{
					Action: dto.Action{
						Type:    "callback",
						Label:   "📅 Сегодня",
						Payload: helpers.MakePayload(map[string]string{"action": enums.AdminBookingsToday.String()}),
					},
				},
				{
					Action: dto.Action{
						Type:    "callback",
						Label:   "🗓 Ближайшие",
						Payload: helpers.MakePayload(map[string]string{"action": enums.AdminBookingsUpcoming.String()}),
					},
				},
			},
			{
				{
					Action: dto.Action{
						Type:    "callback",
						Label:   "Свободные окна",
						Payload: helpers.MakePayload(map[string]string{"action": enums.AdminFreeSlots.String()}),
					},
				},
			},
		},
	}
}

// BuildBookingActionsKeyboard — действия по карточке в зависимости от статуса.
func (s *AdminService) BuildBookingActionsKeyboard(appointmentID uuid.UUID, status string) *dto.Keyboard {
	id := appointmentID.String()
	kb := &dto.Keyboard{Inline: true}

	switch status {
	case domain.AppointmentStatusPending:
		kb.Buttons = append(kb.Buttons, []dto.Button{
			{
				Action: dto.Action{
					Type:  "callback",
					Label: "✅ Подтвердить",
					Payload: helpers.MakePayload(map[string]string{
						"action": enums.AdminConfirm.String(),
						"id":     id,
					}),
				},
			},
			{
				Action: dto.Action{
					Type:  "callback",
					Label: "❌ Отменить",
					Payload: helpers.MakePayload(map[string]string{
						"action": enums.AdminCancel.String(),
						"id":     id,
					}),
				},
			},
		})
	case domain.AppointmentStatusConfirmed:
		kb.Buttons = append(kb.Buttons, []dto.Button{
			{
				Action: dto.Action{
					Type:  "callback",
					Label: "✅ Завершить работы",
					Payload: helpers.MakePayload(map[string]string{
						"action": enums.AdminComplete.String(),
						"id":     id,
					}),
				},
			},
			{
				Action: dto.Action{
					Type:  "callback",
					Label: "❌ Отменить",
					Payload: helpers.MakePayload(map[string]string{
						"action": enums.AdminCancel.String(),
						"id":     id,
					}),
				},
			},
		})
	}

	kb.Buttons = append(kb.Buttons, []dto.Button{
		{
			Action: dto.Action{
				Type:  "callback",
				Label: "✉️ Написать клиенту",
				Payload: helpers.MakePayload(map[string]string{
					"action": enums.AdminMessage.String(),
					"id":     id,
				}),
			},
		},
	})

	return kb
}

// BuildActWorksKeyboard — завершить ввод работ.
func (s *AdminService) BuildActWorksKeyboard() *dto.Keyboard {
	return &dto.Keyboard{
		Inline: true,
		Buttons: [][]dto.Button{{
			{
				Action: dto.Action{
					Type:    "callback",
					Label:   "Готово — к запчастям",
					Payload: helpers.MakePayload(map[string]string{"action": enums.AdminActDoneWorks.String()}),
				},
			},
		}},
	}
}

// BuildActPartsKeyboard — завершить/пропустить запчасти.
func (s *AdminService) BuildActPartsKeyboard() *dto.Keyboard {
	return &dto.Keyboard{
		Inline: true,
		Buttons: [][]dto.Button{
			{{
				Action: dto.Action{
					Type:    "callback",
					Label:   "Готово — к чеку",
					Payload: helpers.MakePayload(map[string]string{"action": enums.AdminActDoneParts.String()}),
				},
			}},
			{{
				Action: dto.Action{
					Type:    "callback",
					Label:   "Без запчастей",
					Payload: helpers.MakePayload(map[string]string{"action": enums.AdminActSkipParts.String()}),
				},
			}},
		},
	}
}

// BuildActReceiptKeyboard — пропуск фото чека.
func (s *AdminService) BuildActReceiptKeyboard() *dto.Keyboard {
	return &dto.Keyboard{
		Inline: true,
		Buttons: [][]dto.Button{{
			{
				Action: dto.Action{
					Type:    "callback",
					Label:   "Пропустить чек",
					Payload: helpers.MakePayload(map[string]string{"action": enums.AdminActSkipReceipt.String()}),
				},
			},
		}},
	}
}

// ListToday — записи на сегодня.
func (s *AdminService) ListToday(ctx context.Context) ([]domain.AdminBookingView, error) {
	now := time.Now()
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	return s.appointmentRepository.FindAdminBookingsOnDate(ctx, s.appointmentRepository.Pool(), day)
}

// ListUpcoming — ближайшие записи.
func (s *AdminService) ListUpcoming(ctx context.Context) ([]domain.AdminBookingView, error) {
	return s.appointmentRepository.FindAdminBookingsUpcoming(
		ctx, s.appointmentRepository.Pool(), time.Now(), adminUpcomingLimit,
	)
}

// GetBooking — карточка записи.
func (s *AdminService) GetBooking(ctx context.Context, id uuid.UUID) (*domain.AdminBookingView, error) {
	view, err := s.appointmentRepository.FindAdminBookingByID(ctx, s.appointmentRepository.Pool(), id)
	if err != nil {
		return nil, fmt.Errorf("[GetBooking]: %w", err)
	}
	return view, nil
}

// ConfirmBooking подтверждает запись.
func (s *AdminService) ConfirmBooking(ctx context.Context, id uuid.UUID) (*domain.AdminBookingView, error) {
	if err := s.appointmentRepository.UpdateStatus(
		ctx, s.appointmentRepository.Pool(), id, domain.AppointmentStatusConfirmed,
	); err != nil {
		return nil, fmt.Errorf("[ConfirmBooking]: %w", err)
	}
	return s.GetBooking(ctx, id)
}

// CancelBooking отменяет запись и освобождает окно.
func (s *AdminService) CancelBooking(ctx context.Context, id uuid.UUID) (*domain.AdminBookingView, error) {
	err := s.appointmentRepository.WithTx(ctx, func(q database.Querier) error {
		appt, err := s.appointmentRepository.FindByID(ctx, q, id)
		if err != nil {
			return err
		}
		if appt == nil {
			return fmt.Errorf("appointment not found")
		}
		if err := s.appointmentRepository.UpdateStatus(ctx, q, id, domain.AppointmentStatusCanceled); err != nil {
			return err
		}
		return s.slotRepository.MarkFree(ctx, q, appt.SlotID)
	})
	if err != nil {
		return nil, fmt.Errorf("[CancelBooking]: %w", err)
	}
	return s.GetBooking(ctx, id)
}

// FreeSlotsToday — свободные окна на сегодня и ближайшие дни (до 6).
func (s *AdminService) FreeSlotsToday(ctx context.Context) ([]domain.Slot, error) {
	if err := (&BookingService{
		BaseService:    s.BaseService,
		slotRepository: s.slotRepository,
	}).EnsureUpcomingSlots(ctx); err != nil {
		return nil, err
	}
	return s.slotRepository.FindFreeUpcoming(ctx, s.slotRepository.Pool(), time.Now(), 6)
}

// BuildBookingsListKeyboard — кнопки «открыть» по записям.
func (s *AdminService) BuildBookingsListKeyboard(bookings []domain.AdminBookingView) *dto.Keyboard {
	kb := &dto.Keyboard{Inline: true}
	for _, b := range bookings {
		label := b.SlotDisplay
		if len([]rune(label)) > 36 {
			label = string([]rune(label)[:36])
		}
		kb.Buttons = append(kb.Buttons, []dto.Button{
			{
				Action: dto.Action{
					Type:  "callback",
					Label: label,
					Payload: helpers.MakePayload(map[string]string{
						"action": enums.AdminOpenBooking.String(),
						"id":     b.AppointmentID.String(),
					}),
				},
			},
		})
	}
	return kb
}
