package repositories

import (
	"context"
	"ecommerce/internal/vk/domain"
	"ecommerce/pkg/database"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type ReminderRepository struct {
	*database.BaseRepository
}

func NewReminderRepository(base *database.BaseRepository) *ReminderRepository {
	return &ReminderRepository{base}
}

// CancelPendingTO отменяет неотправленные TO-напоминания по авто.
func (r *ReminderRepository) CancelPendingTO(ctx context.Context, q database.Querier, carID uuid.UUID) error {
	_, err := q.Exec(ctx, `
		UPDATE vk.reminders
		SET status = $1
		WHERE car_id = $2
		  AND reminder_type = $3
		  AND status = $4
		  AND sent_at IS NULL
	`, domain.ReminderStatusCanceled, carID, domain.ReminderTypeTO, domain.ReminderStatusPending)
	if err != nil {
		return fmt.Errorf("ReminderRepository.CancelPendingTO: %w", err)
	}
	return nil
}

// Create создаёт напоминание.
func (r *ReminderRepository) Create(ctx context.Context, q database.Querier, rem *domain.Reminder) error {
	if rem.ReminderType == "" {
		rem.ReminderType = domain.ReminderTypeTO
	}
	if rem.Status == "" {
		rem.Status = domain.ReminderStatusPending
	}
	err := q.QueryRow(ctx, `
		INSERT INTO vk.reminders (car_id, reminder_type, due_date, status)
		VALUES ($1, $2, $3::date, $4)
		RETURNING id, created_at
	`, rem.CarID, rem.ReminderType, rem.DueDate, rem.Status).Scan(&rem.ID, &rem.CreatedAt)
	if err != nil {
		return fmt.Errorf("ReminderRepository.Create: %w", err)
	}
	return nil
}

// ScheduleNextTO отменяет старые pending и ставит новое due = from + 6 месяцев.
func (r *ReminderRepository) ScheduleNextTO(
	ctx context.Context,
	q database.Querier,
	carID uuid.UUID,
	from time.Time,
) error {
	if err := r.CancelPendingTO(ctx, q, carID); err != nil {
		return err
	}
	due := from.AddDate(0, domain.TOIntervalMonths, 0)
	due = time.Date(due.Year(), due.Month(), due.Day(), 0, 0, 0, 0, from.Location())
	rem := &domain.Reminder{
		CarID:        carID,
		ReminderType: domain.ReminderTypeTO,
		DueDate:      due,
		Status:       domain.ReminderStatusPending,
	}
	return r.Create(ctx, q, rem)
}

// FindDueTO — pending TO, у которых эффективная дата <= day.
func (r *ReminderRepository) FindDueTO(
	ctx context.Context,
	q database.Querier,
	day time.Time,
) ([]domain.TODueView, error) {
	dayStart := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
	rows, err := q.Query(ctx, `
		SELECT
			r.id, r.car_id, r.due_date,
			u.vk_id, c.brand, c.model, c.license_plate
		FROM vk.reminders r
		JOIN vk.cars c ON c.id = r.car_id
		JOIN vk.users u ON u.id = c.user_id
		WHERE r.reminder_type = $1
		  AND r.status = $2
		  AND r.sent_at IS NULL
		  AND COALESCE(r.snooze_until, r.due_date) <= $3::date
		ORDER BY r.due_date, c.license_plate
	`, domain.ReminderTypeTO, domain.ReminderStatusPending, dayStart)
	if err != nil {
		return nil, fmt.Errorf("ReminderRepository.FindDueTO: %w", err)
	}
	defer rows.Close()

	var out []domain.TODueView
	for rows.Next() {
		var v domain.TODueView
		var due time.Time
		if err := rows.Scan(
			&v.ReminderID, &v.CarID, &due,
			&v.ClientVkID, &v.CarBrand, &v.CarModel, &v.LicensePlate,
		); err != nil {
			return nil, fmt.Errorf("ReminderRepository.FindDueTO scan: %w", err)
		}
		v.DueDate = time.Date(due.Year(), due.Month(), due.Day(), 0, 0, 0, 0, day.Location())
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ReminderRepository.FindDueTO rows: %w", err)
	}
	return out, nil
}

// MarkSent помечает напоминание отправленным.
func (r *ReminderRepository) MarkSent(ctx context.Context, q database.Querier, id uuid.UUID) (bool, error) {
	tag, err := q.Exec(ctx, `
		UPDATE vk.reminders
		SET status = $1, sent_at = NOW()
		WHERE id = $2
		  AND status = $3
		  AND sent_at IS NULL
	`, domain.ReminderStatusSent, id, domain.ReminderStatusPending)
	if err != nil {
		return false, fmt.Errorf("ReminderRepository.MarkSent: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

// ListCarsNeedingTOSchedule — авто без активного pending TO.
func (r *ReminderRepository) ListCarsNeedingTOSchedule(
	ctx context.Context,
	q database.Querier,
) ([]uuid.UUID, []time.Time, error) {
	rows, err := q.Query(ctx, `
		SELECT
			c.id,
			COALESCE(
				(SELECT MAX(sr.service_date)::timestamp
				 FROM vk.service_records sr WHERE sr.car_id = c.id),
				c.created_at
			) AS base_at
		FROM vk.cars c
		WHERE NOT EXISTS (
			SELECT 1
			FROM vk.reminders r
			WHERE r.car_id = c.id
			  AND r.reminder_type = $1
			  AND r.status = $2
			  AND r.sent_at IS NULL
		)
	`, domain.ReminderTypeTO, domain.ReminderStatusPending)
	if err != nil {
		return nil, nil, fmt.Errorf("ReminderRepository.ListCarsNeedingTOSchedule: %w", err)
	}
	defer rows.Close()

	var ids []uuid.UUID
	var bases []time.Time
	for rows.Next() {
		var id uuid.UUID
		var base time.Time
		if err := rows.Scan(&id, &base); err != nil {
			return nil, nil, fmt.Errorf("ReminderRepository.ListCarsNeedingTOSchedule scan: %w", err)
		}
		ids = append(ids, id)
		bases = append(bases, base)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return ids, bases, nil
}

// HasPendingTO — есть ли неотправленное TO-напоминание.
func (r *ReminderRepository) HasPendingTO(ctx context.Context, q database.Querier, carID uuid.UUID) (bool, error) {
	var id uuid.UUID
	err := q.QueryRow(ctx, `
		SELECT id FROM vk.reminders
		WHERE car_id = $1 AND reminder_type = $2 AND status = $3 AND sent_at IS NULL
		LIMIT 1
	`, carID, domain.ReminderTypeTO, domain.ReminderStatusPending).Scan(&id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return false, nil
		}
		return false, fmt.Errorf("ReminderRepository.HasPendingTO: %w", err)
	}
	return true, nil
}
