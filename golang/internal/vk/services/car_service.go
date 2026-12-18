package services

import (
	"context"
	"ecommerce/internal/vk/domain"
	"ecommerce/internal/vk/enums"
	"ecommerce/internal/vk/repositories"
	"ecommerce/pkg/database"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
)

type CarService struct {
	*BaseService
	carRepository      *repositories.CarRepository
	userRepository     *repositories.UserRepository
	reminderRepository *repositories.ReminderRepository
}

// NewCarService - construct
func NewCarService(
	baseService *BaseService,
	carRepository *repositories.CarRepository,
	userRepository *repositories.UserRepository,
	reminderRepository *repositories.ReminderRepository,
) *CarService {
	return &CarService{
		BaseService:        baseService,
		carRepository:      carRepository,
		userRepository:     userRepository,
		reminderRepository: reminderRepository,
	}
}

// AddCar - Добавление авто
func (s *CarService) AddCar(ctx context.Context, q database.Querier, FromID int) (*domain.Car, error) {

	user, err := s.userRepository.FindByVkID(ctx, q, FromID)
	if err != nil {
		return nil, fmt.Errorf("[AddCar]: DB Query timed out waiting for user: %w", err)
	}

	year, err := strconv.Atoi(user.TempData.Get("reg_year"))
	if err != nil {
		return nil, fmt.Errorf("[AddCar]: failed to convert year: %w", err)
	}

	mileage, err := strconv.Atoi(user.TempData.Get("reg_mileage"))
	if err != nil {
		return nil, fmt.Errorf("[AddCar]: failed to convert mileage: %w", err)
	}

	car := &domain.Car{
		UserID:       user.ID,
		Brand:        user.TempData.Get("reg_brand"),
		Model:        user.TempData.Get("reg_model"),
		Year:         year,
		LicensePlate: user.TempData.Get("reg_plate"),
		Mileage:      mileage,
	}

	err = s.carRepository.Create(ctx, q, car)
	if err != nil {
		return nil, fmt.Errorf("[AddCar]: DB Query timed out waiting for car: %w", err)
	}

	if s.reminderRepository != nil {
		if err := s.reminderRepository.ScheduleNextTO(ctx, q, car.ID, time.Now()); err != nil {
			s.logger.Error(fmt.Sprintf("[AddCar] schedule TO reminder: %v", err))
		}
	}

	return car, nil
}

// FindCar - Получение авто по пользователю (с историей ТО).
func (s *CarService) FindCar(ctx context.Context, FromID uuid.UUID) (*domain.Car, error) {
	car, err := s.carRepository.FindByUserID(ctx, s.carRepository.Pool(), FromID)
	if err != nil {
		return nil, fmt.Errorf("[FindCar]: DB Query timed out waiting for car: %w", err)
	}

	history, err := s.carRepository.ListHistoryByCarID(ctx, s.carRepository.Pool(), car.ID, 20)
	if err != nil {
		return nil, fmt.Errorf("[FindCar] history: %w", err)
	}
	car.History = history

	return car, nil
}

// SaveCar - сохранение авто
func (s *CarService) SaveCar(ctx context.Context, FromID int) (*domain.Car, error) {
	var car *domain.Car
	err := s.userRepository.WithTx(ctx, func(q database.Querier) error {
		var err error
		car, err = s.AddCar(ctx, q, FromID)
		if err != nil {
			return fmt.Errorf("[handleSaveCar] Error AddCar for to user %s", err.Error())
		}

		err = s.userRepository.UpdateUserState(ctx, q, FromID, enums.Idle)
		if err != nil {
			return fmt.Errorf("[handleSaveCar] Error update state for user %s", err.Error())
		}

		err = s.userRepository.UpdateUserTempData(ctx, q, FromID, domain.TempData{})
		if err != nil {
			return fmt.Errorf("[handleSaveCar] Error save tmpData for user %s", err.Error())
		}

		return nil
	})

	if err != nil {
		return nil, err // Если транзакция упала, возвращаем ошибку
	}

	return car, nil
}
