package domain

import (
	"ecommerce/internal/vk/enums"
	"time"

	"github.com/google/uuid"
)

type TempData map[string]string

func (t *TempData) Set(key, value string) {
	if *t == nil {
		*t = TempData{}
	}

	(*t)[key] = value
}

func (t *TempData) Get(key string) string {
	if *t == nil {
		return ""
	}
	return (*t)[key]
}

// User пользователь в нашей системе
type User struct {
	ID        uuid.UUID   `json:"id"`
	VkID      int         `json:"vk_id"`
	FirstName string      `json:"first_name"`
	LastName  string      `json:"last_name"`
	Phone     string      `json:"phone"`
	Role      string      `json:"role"`
	State     enums.State `json:"state"`
	TempData  TempData    `json:"temp_data"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}
