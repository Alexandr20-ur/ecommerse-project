package app

import (
	"ecommerce/internal/auth"
	"ecommerce/internal/product"
	"ecommerce/internal/vk/repositories"
	"ecommerce/pkg/database"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repositories struct {
	User          *auth.UserRepository
	Product       *product.Repository
	VkUser        *repositories.UserRepository
	VkCar         *repositories.CarRepository
	VkSlot        *repositories.SlotRepository
	VkAppointment *repositories.AppointmentRepository
	VkAct         *repositories.ActRepository
	VkReminder    *repositories.ReminderRepository
}

func newRepositories(pool *pgxpool.Pool) *Repositories {
	base := database.NewBaseRepository(pool)
	return &Repositories{
		User:          auth.NewUserRepository(base),
		Product:       product.NewRepository(base),
		VkUser:        repositories.NewUserRepository(base),
		VkCar:         repositories.NewCarRepository(base),
		VkSlot:        repositories.NewSlotRepository(base),
		VkAppointment: repositories.NewAppointmentRepository(base),
		VkAct:         repositories.NewActRepository(base),
		VkReminder:    repositories.NewReminderRepository(base),
	}
}
