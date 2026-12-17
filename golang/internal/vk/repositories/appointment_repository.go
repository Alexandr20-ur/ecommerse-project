package repositories

import (
	"context"
	"ecommerce/internal/vk/domain"
	"ecommerce/pkg/database"
	"fmt"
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
