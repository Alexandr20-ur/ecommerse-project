package repositories

import (
	"context"
	"ecommerce/internal/vk/domain"
	"ecommerce/internal/vk/enums"
	"ecommerce/pkg/database"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type UserRepository struct {
	*database.BaseRepository
}

func NewUserRepository(base *database.BaseRepository) *UserRepository {
	return &UserRepository{base}
}

// Create Создаем пользователя в системе.
func (r *UserRepository) Create(ctx context.Context, q database.Querier, user *domain.User) error {
	role := user.Role
	if role == "" {
		role = domain.RoleClient
	}

	query := `INSERT INTO vk.users(id, vk_id, first_name, last_name, phone, role, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err := q.Exec(
		ctx,
		query,
		user.ID,
		user.VkID,
		user.FirstName,
		user.LastName,
		user.Phone,
		role,
		user.CreatedAt,
		user.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("UserRepository.Create: %w", err)
	}

	return nil
}

// FindAdmins возвращает пользователей с role=admin.
func (r *UserRepository) FindAdmins(ctx context.Context, q database.Querier) ([]domain.User, error) {
	rows, err := q.Query(ctx, `
		SELECT id, vk_id, first_name, last_name, phone, role, state, temp_data, created_at, updated_at
		FROM vk.users
		WHERE role = $1
		ORDER BY created_at
	`, domain.RoleAdmin)
	if err != nil {
		return nil, fmt.Errorf("UserRepository.FindAdmins: %w", err)
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(
			&u.ID, &u.VkID, &u.FirstName, &u.LastName, &u.Phone,
			&u.Role, &u.State, &u.TempData, &u.CreatedAt, &u.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("UserRepository.FindAdmins scan: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("UserRepository.FindAdmins rows: %w", err)
	}
	return users, nil
}

// FindByVkID получение пользователя по ид в вк
func (r *UserRepository) FindByVkID(ctx context.Context, q database.Querier, id int) (*domain.User, error) {
	u, err := r.findOne(ctx, q, "vk_id", id)
	if err != nil {
		return nil, fmt.Errorf("[FindByVkID] user not found for vk_id: %w", err)
	}

	return u, nil
}

// FindByID получение пользователя по внутреннему UUID.
func (r *UserRepository) FindByID(ctx context.Context, q database.Querier, id uuid.UUID) (*domain.User, error) {
	u, err := r.findOne(ctx, q, "id", id)
	if err != nil {
		return nil, fmt.Errorf("[FindByID] user not found: %w", err)
	}
	return u, nil
}

func (r *UserRepository) UpdateUserTempData(ctx context.Context, q database.Querier, vkUserID int, data map[string]string) error {
	bytes, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("[UpdateUserTempData] json.Marshal: %w", err)
	}

	_, err = q.Exec(ctx, "UPDATE vk.users SET temp_data = $1 WHERE vk_id = $2", bytes, vkUserID)
	if err != nil {
		return fmt.Errorf("[UpdateUserTempData] UpdateUserTempData: %w", err)
	}

	return nil
}

func (r *UserRepository) UpdateUserState(ctx context.Context, q database.Querier, vkUserId int, state enums.State) error {
	query := "UPDATE vk.users SET state = $1 WHERE vk_id = $2"
	tag, err := q.Exec(ctx, query, state, vkUserId)
	if err != nil {
		return fmt.Errorf("[UpdateUserState] UpdateUserState: %w", err)
	}

	rowAffected := tag.RowsAffected()
	if rowAffected == 0 {
		return fmt.Errorf("[UpdateUserState] UpdateUserState: no rows affected %w", pgx.ErrNoRows)
	}

	return nil
}

func (r *UserRepository) findOne(ctx context.Context, q database.Querier, field string, value any) (*domain.User, error) {
	builder := database.Query().
		Select("id", "vk_id", "first_name", "last_name", "phone", "role", "state", "temp_data", "created_at", "updated_at").
		From("vk.users").
		Where(field, "=", value)

	query, args, err := builder.ToSql()
	if err != nil {
		return nil, fmt.Errorf("[findOne] Builder: %w", err)
	}

	var u domain.User

	err = q.QueryRow(ctx, query, args...).Scan(
		&u.ID,
		&u.VkID,
		&u.FirstName,
		&u.LastName,
		&u.Phone,
		&u.Role,
		&u.State,
		&u.TempData,
		&u.CreatedAt,
		&u.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("[findOne] error for scan: %w", err)
	}

	return &u, nil
}
