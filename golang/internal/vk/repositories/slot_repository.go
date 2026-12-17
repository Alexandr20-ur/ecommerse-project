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

type SlotRepository struct {
	*database.BaseRepository
}

func NewSlotRepository(base *database.BaseRepository) *SlotRepository {
	return &SlotRepository{base}
}

const slotSelect = `
	SELECT
		id,
		slot_date,
		(slot_date + start_time) AS start_at,
		(slot_date + end_time) AS end_at,
		status,
		created_at,
		updated_at
	FROM vk.slots
`

// CreateMany вставляет слоты, дубликаты по (slot_date, start_time) игнорирует.
func (r *SlotRepository) CreateMany(ctx context.Context, q database.Querier, slots []domain.Slot) error {
	if len(slots) == 0 {
		return nil
	}

	for _, slot := range slots {
		_, err := q.Exec(ctx, `
			INSERT INTO vk.slots (id, slot_date, start_time, end_time, status)
			VALUES ($1, $2::date, $3::time, $4::time, $5)
			ON CONFLICT (slot_date, start_time) DO NOTHING
		`, slot.ID, slot.SlotDate, slot.StartTime, slot.EndTime, slot.Status)
		if err != nil {
			return fmt.Errorf("SlotRepository.CreateMany: %w", err)
		}
	}

	return nil
}

// FindFreeUpcoming возвращает ближайшие свободные слоты начиная с from.
func (r *SlotRepository) FindFreeUpcoming(ctx context.Context, q database.Querier, from time.Time, limit int) ([]domain.Slot, error) {
	rows, err := q.Query(ctx, slotSelect+`
		WHERE status = $1
		  AND (slot_date + start_time) >= $2::timestamp
		ORDER BY slot_date, start_time
		LIMIT $3
	`, domain.SlotStatusFree, from, limit)
	if err != nil {
		return nil, fmt.Errorf("SlotRepository.FindFreeUpcoming: %w", err)
	}
	defer rows.Close()

	return scanSlots(rows)
}

// FindFreeByDate возвращает свободные слоты на конкретную дату.
func (r *SlotRepository) FindFreeByDate(ctx context.Context, q database.Querier, date time.Time, limit int) ([]domain.Slot, error) {
	rows, err := q.Query(ctx, slotSelect+`
		WHERE status = $1
		  AND slot_date = $2::date
		ORDER BY start_time
		LIMIT $3
	`, domain.SlotStatusFree, date, limit)
	if err != nil {
		return nil, fmt.Errorf("SlotRepository.FindFreeByDate: %w", err)
	}
	defer rows.Close()

	return scanSlots(rows)
}

// FindByID возвращает слот по id.
func (r *SlotRepository) FindByID(ctx context.Context, q database.Querier, id uuid.UUID) (*domain.Slot, error) {
	row := q.QueryRow(ctx, slotSelect+` WHERE id = $1`, id)

	slot, err := scanSlot(row)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("SlotRepository.FindByID: %w", err)
	}

	return slot, nil
}

// MarkBooked помечает свободный слот как booked. Возвращает false, если слот уже занят.
func (r *SlotRepository) MarkBooked(ctx context.Context, q database.Querier, id uuid.UUID) (bool, error) {
	tag, err := q.Exec(ctx, `
		UPDATE vk.slots
		SET status = $1, updated_at = NOW()
		WHERE id = $2 AND status = $3
	`, domain.SlotStatusBooked, id, domain.SlotStatusFree)
	if err != nil {
		return false, fmt.Errorf("SlotRepository.MarkBooked: %w", err)
	}

	return tag.RowsAffected() == 1, nil
}

// MarkFree освобождает забронированный слот.
func (r *SlotRepository) MarkFree(ctx context.Context, q database.Querier, id uuid.UUID) error {
	_, err := q.Exec(ctx, `
		UPDATE vk.slots
		SET status = $1, updated_at = NOW()
		WHERE id = $2
	`, domain.SlotStatusFree, id)
	if err != nil {
		return fmt.Errorf("SlotRepository.MarkFree: %w", err)
	}
	return nil
}

func scanSlots(rows pgx.Rows) ([]domain.Slot, error) {
	var slots []domain.Slot
	for rows.Next() {
		slot, err := scanSlot(rows)
		if err != nil {
			return nil, err
		}
		slots = append(slots, *slot)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("SlotRepository.scanSlots: %w", err)
	}
	return slots, nil
}

type slotScanner interface {
	Scan(dest ...any) error
}

func scanSlot(row slotScanner) (*domain.Slot, error) {
	var slot domain.Slot

	err := row.Scan(
		&slot.ID,
		&slot.SlotDate,
		&slot.StartTime,
		&slot.EndTime,
		&slot.Status,
		&slot.CreatedAt,
		&slot.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	slot.SlotDate = time.Date(slot.SlotDate.Year(), slot.SlotDate.Month(), slot.SlotDate.Day(), 0, 0, 0, 0, time.Local)
	return &slot, nil
}
