package services

import (
	"context"
	"ecommerce/internal/config"
	"ecommerce/internal/vk/domain"
	"ecommerce/internal/vk/repositories"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// TOReminderService — плановые напоминания «пора на ТО» раз в 6 месяцев.
type TOReminderService struct {
	*BaseService
	reminderRepository *repositories.ReminderRepository
	serviceCfg         *config.ServiceConfig
}

func NewTOReminderService(
	base *BaseService,
	reminderRepository *repositories.ReminderRepository,
	serviceCfg *config.ServiceConfig,
) *TOReminderService {
	return &TOReminderService{
		BaseService:        base,
		reminderRepository: reminderRepository,
		serviceCfg:         serviceCfg,
	}
}

// TOReminderResult — итог прогона.
type TOReminderResult struct {
	Day       time.Time
	Ensured   int
	Found     int
	Sent      int
	Failed    int
	Skipped   int
	Rescheduled int
}

// ScheduleNextTO ставит следующее напоминание через 6 месяцев от from.
func (s *TOReminderService) ScheduleNextTO(ctx context.Context, carID uuid.UUID, from time.Time) error {
	return s.reminderRepository.ScheduleNextTO(ctx, s.reminderRepository.Pool(), carID, from)
}

// EnsureSchedules создаёт pending TO для авто без активного напоминания.
func (s *TOReminderService) EnsureSchedules(ctx context.Context, today time.Time) (int, error) {
	ids, bases, err := s.reminderRepository.ListCarsNeedingTOSchedule(ctx, s.reminderRepository.Pool())
	if err != nil {
		return 0, err
	}
	n := 0
	for i, carID := range ids {
		base := bases[i].In(today.Location())
		dueFrom := time.Date(base.Year(), base.Month(), base.Day(), 0, 0, 0, 0, today.Location())
		// Если due уже в прошлом — due = today, чтобы ушло на этом прогоне.
		due := dueFrom.AddDate(0, domain.TOIntervalMonths, 0)
		if due.Before(today) {
			dueFrom = today.AddDate(0, -domain.TOIntervalMonths, 0)
		}
		if err := s.reminderRepository.ScheduleNextTO(ctx, s.reminderRepository.Pool(), carID, dueFrom); err != nil {
			s.logger.Error(fmt.Sprintf("[EnsureSchedules] car %s: %v", carID, err))
			continue
		}
		n++
	}
	return n, nil
}

// RunDueReminders шлёт due TO-напоминания и планирует следующие через 6 месяцев.
func (s *TOReminderService) RunDueReminders(ctx context.Context, today time.Time) (TOReminderResult, error) {
	day := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())
	result := TOReminderResult{Day: day}

	ensured, err := s.EnsureSchedules(ctx, day)
	if err != nil {
		return result, err
	}
	result.Ensured = ensured

	items, err := s.reminderRepository.FindDueTO(ctx, s.reminderRepository.Pool(), day)
	if err != nil {
		return result, err
	}
	result.Found = len(items)

	for _, item := range items {
		text := FormatTODueReminder(item, s.serviceCfg.Name, s.serviceCfg.City)
		if err := s.SendMessage(ctx, item.ClientVkID, item.ClientVkID, text, nil); err != nil {
			s.logger.Error(fmt.Sprintf(
				"[RunDueReminders] send %s vk=%d: %v", item.ReminderID, item.ClientVkID, err,
			))
			result.Failed++
			continue
		}

		ok, err := s.reminderRepository.MarkSent(ctx, s.reminderRepository.Pool(), item.ReminderID)
		if err != nil {
			s.logger.Error(fmt.Sprintf("[RunDueReminders] mark %s: %v", item.ReminderID, err))
			result.Failed++
			continue
		}
		if !ok {
			result.Skipped++
			continue
		}
		result.Sent++

		if err := s.reminderRepository.ScheduleNextTO(ctx, s.reminderRepository.Pool(), item.CarID, day); err != nil {
			s.logger.Error(fmt.Sprintf("[RunDueReminders] reschedule car %s: %v", item.CarID, err))
			continue
		}
		result.Rescheduled++
	}

	return result, nil
}

// FormatTODueReminder — текст VK-сообщения.
func FormatTODueReminder(v domain.TODueView, serviceName, city string) string {
	if serviceName == "" {
		serviceName = "АвтоМастер"
	}
	msg := "Пора пройти плановое ТО.\n" +
		"🚗 " + v.CarLabel() + "\n" +
		"Рекомендуем записаться в ближайшее время."
	if city != "" {
		msg += "\n" + serviceName + " (" + city + ")"
	} else {
		msg += "\n" + serviceName
	}
	return msg
}
