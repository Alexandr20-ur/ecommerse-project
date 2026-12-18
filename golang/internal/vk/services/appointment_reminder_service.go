package services

import (
	"context"
	"ecommerce/internal/config"
	"ecommerce/internal/vk/domain"
	"ecommerce/internal/vk/repositories"
	"fmt"
	"time"
)

// AppointmentReminderService — one-shot рассылка напоминаний о записи на ТО.
type AppointmentReminderService struct {
	*BaseService
	appointmentRepository *repositories.AppointmentRepository
	serviceCfg            *config.ServiceConfig
}

func NewAppointmentReminderService(
	base *BaseService,
	appointmentRepository *repositories.AppointmentRepository,
	serviceCfg *config.ServiceConfig,
) *AppointmentReminderService {
	return &AppointmentReminderService{
		BaseService:           base,
		appointmentRepository: appointmentRepository,
		serviceCfg:            serviceCfg,
	}
}

// ReminderResult — итог прогона крон-задачи.
type ReminderResult struct {
	Day      time.Time
	Found    int
	Sent     int
	Failed   int
	Skipped  int
}

// RunVisitReminders шлёт напоминания клиентам с записью на targetDay (обычно завтра).
func (s *AppointmentReminderService) RunVisitReminders(ctx context.Context, targetDay time.Time) (ReminderResult, error) {
	day := time.Date(targetDay.Year(), targetDay.Month(), targetDay.Day(), 0, 0, 0, 0, targetDay.Location())
	result := ReminderResult{Day: day}

	bookings, err := s.appointmentRepository.FindDueForVisitReminder(
		ctx, s.appointmentRepository.Pool(), day,
	)
	if err != nil {
		return result, err
	}
	result.Found = len(bookings)

	for _, b := range bookings {
		text := FormatVisitReminder(b, s.serviceCfg.Name, s.serviceCfg.City)
		if err := s.SendMessage(ctx, b.ClientVkID, b.ClientVkID, text, nil); err != nil {
			s.logger.Error(fmt.Sprintf(
				"[RunVisitReminders] send %s vk=%d: %v", b.AppointmentID, b.ClientVkID, err,
			))
			result.Failed++
			continue
		}

		ok, err := s.appointmentRepository.MarkVisitReminded(
			ctx, s.appointmentRepository.Pool(), b.AppointmentID,
		)
		if err != nil {
			s.logger.Error(fmt.Sprintf(
				"[RunVisitReminders] mark %s: %v", b.AppointmentID, err,
			))
			result.Failed++
			continue
		}
		if !ok {
			result.Skipped++
			continue
		}
		result.Sent++
	}

	return result, nil
}

// FormatVisitReminder — текст VK-сообщения клиенту.
func FormatVisitReminder(b domain.AdminBookingView, serviceName, city string) string {
	if serviceName == "" {
		serviceName = "АвтоМастер"
	}
	msg := "Напоминание: завтра у вас запись на ТО.\n" +
		"📅 " + b.SlotDisplay + "\n" +
		"🚗 " + b.CarLabel() + "\n" +
		"🔧 " + b.WorkLabel()
	if city != "" {
		msg += "\nЖдём вас в " + serviceName + " (" + city + ")!"
	} else {
		msg += "\nЖдём вас в " + serviceName + "!"
	}
	return msg
}

// TomorrowIn возвращает завтрашнюю дату в loc (только день).
func TomorrowIn(now time.Time, loc *time.Location) time.Time {
	if loc == nil {
		loc = time.Local
	}
	local := now.In(loc)
	day := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
	return day.AddDate(0, 0, 1)
}
