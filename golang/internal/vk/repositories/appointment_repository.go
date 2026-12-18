package repositories

import (
	"context"
	"ecommerce/internal/vk/domain"
	"ecommerce/pkg/database"
	"fmt"
	"strings"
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
		INSERT INTO vk.appointments (slot_id, car_id, user_id, status, work_type, work_request)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`, appointment.SlotID, appointment.CarID, appointment.UserID, appointment.Status,
		appointment.WorkType, appointment.WorkRequest).Scan(
		&appointment.ID,
		&appointment.CreatedAt,
		&appointment.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("AppointmentRepository.Create: %w", err)
	}

	return nil
}

// UpdateStatus меняет статус записи.
func (r *AppointmentRepository) UpdateStatus(
	ctx context.Context,
	q database.Querier,
	id uuid.UUID,
	status string,
) error {
	tag, err := q.Exec(ctx, `
		UPDATE vk.appointments
		SET status = $1, updated_at = NOW()
		WHERE id = $2
	`, status, id)
	if err != nil {
		return fmt.Errorf("AppointmentRepository.UpdateStatus: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("AppointmentRepository.UpdateStatus: not found")
	}
	return nil
}

// FindByID возвращает запись по id.
func (r *AppointmentRepository) FindByID(
	ctx context.Context,
	q database.Querier,
	id uuid.UUID,
) (*domain.Appointment, error) {
	row := q.QueryRow(ctx, `
		SELECT id, slot_id, car_id, user_id, status, work_type, work_request, created_at, updated_at
		FROM vk.appointments
		WHERE id = $1
	`, id)

	var a domain.Appointment
	err := row.Scan(
		&a.ID, &a.SlotID, &a.CarID, &a.UserID, &a.Status,
		&a.WorkType, &a.WorkRequest, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("AppointmentRepository.FindByID: %w", err)
	}
	return &a, nil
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
		status   string
		slotDate time.Time
		startAt  time.Time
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

// FindAdminBookingsOnDate — записи на конкретный день (pending/confirmed).
func (r *AppointmentRepository) FindAdminBookingsOnDate(
	ctx context.Context,
	q database.Querier,
	day time.Time,
) ([]domain.AdminBookingView, error) {
	dayStart := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.Local)
	return r.findAdminBookings(ctx, q, `
		SELECT
			a.id, a.status, a.work_type, a.work_request,
			s.slot_date, (s.slot_date + s.start_time) AS start_at,
			u.first_name, u.last_name, u.vk_id,
			c.brand, c.model, c.license_plate
		FROM vk.appointments a
		JOIN vk.slots s ON s.id = a.slot_id
		JOIN vk.users u ON u.id = a.user_id
		JOIN vk.cars c ON c.id = a.car_id
		WHERE a.status IN ($1, $2)
		  AND s.slot_date = $3::date
		ORDER BY s.start_time
	`, domain.AppointmentStatusPending, domain.AppointmentStatusConfirmed, dayStart)
}

// FindDueForVisitReminder — активные записи на day без отправленного напоминания.
func (r *AppointmentRepository) FindDueForVisitReminder(
	ctx context.Context,
	q database.Querier,
	day time.Time,
) ([]domain.AdminBookingView, error) {
	dayStart := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
	return r.findAdminBookings(ctx, q, `
		SELECT
			a.id, a.status, a.work_type, a.work_request,
			s.slot_date, (s.slot_date + s.start_time) AS start_at,
			u.first_name, u.last_name, u.vk_id,
			c.brand, c.model, c.license_plate
		FROM vk.appointments a
		JOIN vk.slots s ON s.id = a.slot_id
		JOIN vk.users u ON u.id = a.user_id
		JOIN vk.cars c ON c.id = a.car_id
		WHERE a.status IN ($1, $2)
		  AND a.reminded_at IS NULL
		  AND s.slot_date = $3::date
		ORDER BY s.start_time
	`, domain.AppointmentStatusPending, domain.AppointmentStatusConfirmed, dayStart)
}

// MarkVisitReminded ставит reminded_at, если напоминание ещё не уходило.
func (r *AppointmentRepository) MarkVisitReminded(
	ctx context.Context,
	q database.Querier,
	id uuid.UUID,
) (bool, error) {
	tag, err := q.Exec(ctx, `
		UPDATE vk.appointments
		SET reminded_at = NOW(), updated_at = NOW()
		WHERE id = $1
		  AND reminded_at IS NULL
		  AND status IN ($2, $3)
	`, id, domain.AppointmentStatusPending, domain.AppointmentStatusConfirmed)
	if err != nil {
		return false, fmt.Errorf("AppointmentRepository.MarkVisitReminded: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

// FindAdminBookingsUpcoming — ближайшие активные записи начиная с from.
func (r *AppointmentRepository) FindAdminBookingsUpcoming(
	ctx context.Context,
	q database.Querier,
	from time.Time,
	limit int,
) ([]domain.AdminBookingView, error) {
	return r.findAdminBookings(ctx, q, `
		SELECT
			a.id, a.status, a.work_type, a.work_request,
			s.slot_date, (s.slot_date + s.start_time) AS start_at,
			u.first_name, u.last_name, u.vk_id,
			c.brand, c.model, c.license_plate
		FROM vk.appointments a
		JOIN vk.slots s ON s.id = a.slot_id
		JOIN vk.users u ON u.id = a.user_id
		JOIN vk.cars c ON c.id = a.car_id
		WHERE a.status IN ($1, $2)
		  AND (s.slot_date + s.start_time) >= $3::timestamp
		ORDER BY s.slot_date, s.start_time
		LIMIT $4
	`, domain.AppointmentStatusPending, domain.AppointmentStatusConfirmed, from, limit)
}

// FindAdminBookingByID — одна карточка для админа.
func (r *AppointmentRepository) FindAdminBookingByID(
	ctx context.Context,
	q database.Querier,
	id uuid.UUID,
) (*domain.AdminBookingView, error) {
	rows, err := r.findAdminBookings(ctx, q, `
		SELECT
			a.id, a.status, a.work_type, a.work_request,
			s.slot_date, (s.slot_date + s.start_time) AS start_at,
			u.first_name, u.last_name, u.vk_id,
			c.brand, c.model, c.license_plate
		FROM vk.appointments a
		JOIN vk.slots s ON s.id = a.slot_id
		JOIN vk.users u ON u.id = a.user_id
		JOIN vk.cars c ON c.id = a.car_id
		WHERE a.id = $1
	`, id)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	return &rows[0], nil
}

func (r *AppointmentRepository) findAdminBookings(
	ctx context.Context,
	q database.Querier,
	query string,
	args ...any,
) ([]domain.AdminBookingView, error) {
	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("AppointmentRepository.findAdminBookings: %w", err)
	}
	defer rows.Close()

	var result []domain.AdminBookingView
	for rows.Next() {
		var (
			v        domain.AdminBookingView
			slotDate time.Time
			startAt  time.Time
			first    string
			last     string
		)
		if err := rows.Scan(
			&v.AppointmentID, &v.Status, &v.WorkType, &v.WorkRequest,
			&slotDate, &startAt,
			&first, &last, &v.ClientVkID,
			&v.CarBrand, &v.CarModel, &v.LicensePlate,
		); err != nil {
			return nil, fmt.Errorf("AppointmentRepository.findAdminBookings scan: %w", err)
		}

		slot := domain.Slot{
			SlotDate:  time.Date(slotDate.Year(), slotDate.Month(), slotDate.Day(), 0, 0, 0, 0, time.Local),
			StartTime: startAt,
		}
		v.SlotDisplay = slot.DisplayString()
		v.ClientName = strings.TrimSpace(first + " " + last)
		if v.ClientName == "" {
			v.ClientName = fmt.Sprintf("VK %d", v.ClientVkID)
		}
		result = append(result, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("AppointmentRepository.findAdminBookings rows: %w", err)
	}
	return result, nil
}
