package repositories

import (
	"context"
	"ecommerce/internal/vk/domain"
	"ecommerce/pkg/database"
	"fmt"

	"github.com/google/uuid"
)

type CarRepository struct {
	*database.BaseRepository
}

func NewCarRepository(base *database.BaseRepository) *CarRepository {
	return &CarRepository{base}
}

func (c *CarRepository) Create(ctx context.Context, q database.Querier, car *domain.Car) error {
	query := `
			INSERT INTO vk.cars(user_id, brand, model, year, license_plate, vin, mileage)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id, created_at, updated_at`

	var vin *string

	if car.Vin != nil {
		vin = car.Vin
	}

	err := q.QueryRow(
		ctx,
		query,
		car.UserID,
		car.Brand,
		car.Model,
		car.Year,
		car.LicensePlate,
		vin,
		car.Mileage,
	).Scan(
		&car.ID,        // <-- Записываем реальный ID в структуру
		&car.CreatedAt, // <-- Записываем реальное время
		&car.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("CarRepository.Create(user_id=%s): %w", car.UserID, err)
	}

	return nil
}

func (c *CarRepository) FindByID(ctx context.Context, q database.Querier, id uuid.UUID) (*domain.Car, error) {
	builder := database.Query().
		Select().
		From("vk.cars").
		Where("id", "=", id)

	query, args, err := builder.ToSql()
	if err != nil {
		return nil, err
	}

	var car domain.Car
	err = q.QueryRow(ctx, query, args...).Scan(
		&car.ID,
		&car.UserID,
		&car.Brand,
		&car.Model,
		&car.Year,
		&car.LicensePlate,
		&car.Vin,
		&car.Mileage,
		&car.CreatedAt,
		&car.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("CarRepository.FindByID: %w", err)
	}
	return &car, nil
}

func (c *CarRepository) FindByUserID(ctx context.Context, q database.Querier, userID uuid.UUID) (*domain.Car, error) {
	builder := database.Query().
		Select().
		From("vk.cars").
		Where("user_id", "=", userID)

	query, args, err := builder.ToSql()
	if err != nil {
		return nil, err
	}

	var car domain.Car

	err = q.QueryRow(ctx, query, args...).Scan(
		&car.ID,
		&car.UserID,
		&car.Brand,
		&car.Model,
		&car.Year,
		&car.LicensePlate,
		&car.Vin,
		&car.Mileage,
		&car.CreatedAt,
		&car.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("CarRepository.FindByUserID(user_id=%s): %w", userID, err)
	}

	return &car, nil
}

// ListHistoryByCarID — история ТО из service_records (новые сверху).
func (c *CarRepository) ListHistoryByCarID(
	ctx context.Context,
	q database.Querier,
	carID uuid.UUID,
	limit int,
) ([]domain.ServiceRecord, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := q.Query(ctx, `
		SELECT service_date, description
		FROM vk.service_records
		WHERE car_id = $1
		ORDER BY service_date DESC, created_at DESC
		LIMIT $2
	`, carID, limit)
	if err != nil {
		return nil, fmt.Errorf("CarRepository.ListHistoryByCarID: %w", err)
	}
	defer rows.Close()

	var history []domain.ServiceRecord
	for rows.Next() {
		var rec domain.ServiceRecord
		if err := rows.Scan(&rec.Date, &rec.Description); err != nil {
			return nil, fmt.Errorf("CarRepository.ListHistoryByCarID scan: %w", err)
		}
		history = append(history, rec)
	}
	return history, rows.Err()
}
