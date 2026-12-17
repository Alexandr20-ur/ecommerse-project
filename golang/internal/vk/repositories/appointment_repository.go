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

type AppointmentRepository struct {
	*database.BaseRepository
}

func NewAppointmentRepository(base *database.BaseRepository) *AppointmentRepository {
	return &AppointmentRepository{base}
}

// Create создаёт запись на ТО.
func (r *AppointmentRepository) Create(ctx context.Context, q database.Querier, appointment *domain.Appointment) error {
	err := q.QueryRow(ctx, `
		INSERT INTO vk.appointments (slot_id, car_id, user_id, status)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`, appointment.SlotID, appointment.CarID, appointment.UserID, appointment.Status).Scan(
		&appointment.ID,
		&appointment.CreatedAt,
		&appointment.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("AppointmentRepository.Create: %w", err)
	}

	return nil
}

// FindUpcomingActive возвращает ближайшую активную запись пользователя (pending/confirmed).
func (r *AppointmentRepository) FindUpcomingActive(
	ctx context.Context,
	q database.Querier,
	userID uuid.UUID,
	from time.Time,
) (*domain.AppointmentView, error) {
	row := q.QueryRow(ctx, `
		SELECT
			a.status,
			s.slot_date,
			(s.slot_date + s.start_time) AS start_at
		FROM vk.appointments a
		JOIN vk.slots s ON s.id = a.slot_id
		WHERE a.user_id = $1
		  AND a.status IN ($2, $3)
		  AND (s.slot_date + s.start_time) >= $4::timestamp
		ORDER BY s.slot_date, s.start_time
		LIMIT 1
	`, userID, domain.AppointmentStatusPending, domain.AppointmentStatusConfirmed, from)

	var (
		status    string
		slotDate  time.Time
		startAt   time.Time
	)
	err := row.Scan(&status, &slotDate, &startAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("AppointmentRepository.FindUpcomingActive: %w", err)
	}

	slot := domain.Slot{
		SlotDate:  time.Date(slotDate.Year(), slotDate.Month(), slotDate.Day(), 0, 0, 0, 0, time.Local),
		StartTime: startAt,
		Status:    domain.SlotStatusBooked,
	}

	return &domain.AppointmentView{
		Status:  status,
		Display: slot.DisplayString(),
	}, nil
}
