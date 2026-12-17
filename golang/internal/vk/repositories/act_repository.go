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

type ActRepository struct {
	*database.BaseRepository
}

func NewActRepository(base *database.BaseRepository) *ActRepository {
	return &ActRepository{base}
}

// NextActNumber — А-{YYYY}-{n} по количеству актов за год.
func (r *ActRepository) NextActNumber(ctx context.Context, q database.Querier, year int) (string, error) {
	var count int
	err := q.QueryRow(ctx, `
		SELECT COUNT(*) FROM vk.acts
		WHERE EXTRACT(YEAR FROM service_date) = $1
	`, year).Scan(&count)
	if err != nil {
		return "", fmt.Errorf("ActRepository.NextActNumber: %w", err)
	}
	return fmt.Sprintf("А-%d-%d", year, count+1), nil
}

// Create сохраняет акт.
func (r *ActRepository) Create(ctx context.Context, q database.Querier, act *domain.Act) error {
	err := q.QueryRow(ctx, `
		INSERT INTO vk.acts (
			car_id, appointment_id, act_number, service_date, service_name, service_city,
			total_amount, warranty_months, pdf_url, receipt_key
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING id, created_at
	`, act.CarID, act.AppointmentID, act.ActNumber, act.ServiceDate,
		act.ServiceName, act.ServiceCity, act.TotalAmount, act.WarrantyMonths,
		act.PDFKey, act.ReceiptKey,
	).Scan(&act.ID, &act.CreatedAt)
	if err != nil {
		return fmt.Errorf("ActRepository.Create: %w", err)
	}
	return nil
}

// CreateItem добавляет строку акта.
func (r *ActRepository) CreateItem(ctx context.Context, q database.Querier, item *domain.ActItem) error {
	err := q.QueryRow(ctx, `
		INSERT INTO vk.act_items (act_id, item_type, name, price, quantity)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, total, created_at
	`, item.ActID, item.ItemType, item.Name, item.Price, item.Quantity).Scan(
		&item.ID, &item.Total, &item.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("ActRepository.CreateItem: %w", err)
	}
	return nil
}

// UpdatePDFKey сохраняет S3 key PDF.
func (r *ActRepository) UpdatePDFKey(ctx context.Context, q database.Querier, id uuid.UUID, key string) error {
	_, err := q.Exec(ctx, `UPDATE vk.acts SET pdf_url = $1 WHERE id = $2`, key, id)
	if err != nil {
		return fmt.Errorf("ActRepository.UpdatePDFKey: %w", err)
	}
	return nil
}

// UpdateReceiptKey сохраняет S3 key чека.
func (r *ActRepository) UpdateReceiptKey(ctx context.Context, q database.Querier, id uuid.UUID, key string) error {
	_, err := q.Exec(ctx, `UPDATE vk.acts SET receipt_key = $1 WHERE id = $2`, key, id)
	if err != nil {
		return fmt.Errorf("ActRepository.UpdateReceiptKey: %w", err)
	}
	return nil
}

// FindByID возвращает акт с позициями.
func (r *ActRepository) FindByID(ctx context.Context, q database.Querier, id uuid.UUID) (*domain.Act, error) {
	row := q.QueryRow(ctx, `
		SELECT id, car_id, appointment_id, act_number, service_date, service_name, service_city,
		       total_amount, warranty_months, COALESCE(pdf_url, ''), COALESCE(receipt_key, ''), created_at
		FROM vk.acts WHERE id = $1
	`, id)

	var act domain.Act
	err := row.Scan(
		&act.ID, &act.CarID, &act.AppointmentID, &act.ActNumber, &act.ServiceDate,
		&act.ServiceName, &act.ServiceCity, &act.TotalAmount, &act.WarrantyMonths,
		&act.PDFKey, &act.ReceiptKey, &act.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("ActRepository.FindByID: %w", err)
	}

	items, err := r.listItems(ctx, q, act.ID)
	if err != nil {
		return nil, err
	}
	act.Items = items
	return &act, nil
}

// ListByUserID — акты машин пользователя.
func (r *ActRepository) ListByUserID(ctx context.Context, q database.Querier, userID uuid.UUID, limit int) ([]domain.ActListItem, error) {
	rows, err := q.Query(ctx, `
		SELECT a.id, a.act_number, a.service_date, a.total_amount,
		       c.brand || ' ' || c.model || ' · ' || c.license_plate
		FROM vk.acts a
		JOIN vk.cars c ON c.id = a.car_id
		WHERE c.user_id = $1
		ORDER BY a.service_date DESC, a.created_at DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("ActRepository.ListByUserID: %w", err)
	}
	defer rows.Close()

	var list []domain.ActListItem
	for rows.Next() {
		var item domain.ActListItem
		if err := rows.Scan(&item.ID, &item.ActNumber, &item.ServiceDate, &item.TotalAmount, &item.CarLabel); err != nil {
			return nil, fmt.Errorf("ActRepository.ListByUserID scan: %w", err)
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

// CreateServiceRecord пишет историю обслуживания.
func (r *ActRepository) CreateServiceRecord(
	ctx context.Context,
	q database.Querier,
	carID, actID uuid.UUID,
	serviceDate time.Time,
	description string,
	mileage *int,
) error {
	_, err := q.Exec(ctx, `
		INSERT INTO vk.service_records (car_id, service_date, description, mileage_at_service, act_id)
		VALUES ($1, $2, $3, $4, $5)
	`, carID, serviceDate, description, mileage, actID)
	if err != nil {
		return fmt.Errorf("ActRepository.CreateServiceRecord: %w", err)
	}
	return nil
}

func (r *ActRepository) listItems(ctx context.Context, q database.Querier, actID uuid.UUID) ([]domain.ActItem, error) {
	rows, err := q.Query(ctx, `
		SELECT id, act_id, item_type, name, price, quantity, total, created_at
		FROM vk.act_items WHERE act_id = $1 ORDER BY created_at
	`, actID)
	if err != nil {
		return nil, fmt.Errorf("ActRepository.listItems: %w", err)
	}
	defer rows.Close()

	var items []domain.ActItem
	for rows.Next() {
		var it domain.ActItem
		if err := rows.Scan(&it.ID, &it.ActID, &it.ItemType, &it.Name, &it.Price, &it.Quantity, &it.Total, &it.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}
