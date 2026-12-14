package vk

import (
	"context"
	"ecommerce/internal/config"
	"ecommerce/internal/vk/domain"
	"ecommerce/internal/vk/enums"
	"ecommerce/internal/vk/repositories"
	"ecommerce/pkg/database"
	"ecommerce/pkg/log"
	vkClient "ecommerce/pkg/vk/client"
	"ecommerce/pkg/vk/dto"
	"ecommerce/pkg/vk/helpers"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	logger         *log.Logger
	userRepository *repositories.UserRepository
	carRepository  *repositories.CarRepository
	client         *vkClient.Client
	config         *config.VKConfig
}

func NewService(
	logger *log.Logger,
	userRepository *repositories.UserRepository,
	carRepository *repositories.CarRepository,
	client *vkClient.Client,
	config *config.VKConfig,
) *Service {
	return &Service{
		logger,
		userRepository,
		carRepository,
		client,
		config,
	}
}

// SendMessage Выполняем отправку сообщений
func (s *Service) SendMessage(
	ctx context.Context,
	userID, peerID int,
	text string,
	keyboard *dto.Keyboard,
) error {

	messageParams := dto.MessageParams{
		UserID:   userID,
		PeerID:   peerID,
		Message:  text,
		RandomID: 0,
		V:        s.config.VKApiVersion,
	}

	if keyboard != nil {
		messageParams.Keyboard = keyboard
	}

	_ = s.client.Call(ctx, "messages.send", messageParams)
	return nil
}

// SendMessageEventAnswer Выполняем отправку сообщений на события
func (s *Service) SendMessageEventAnswer(
	ctx context.Context,
	eventID string,
	userID, peerID int,
	data *dto.EventData,
) error {

	messageParams := dto.SendMessageEventAnswer{
		UserID:  userID,
		PeerID:  peerID,
		EventID: eventID,
	}

	if data != nil {
		messageParams.EventData = data
	}

	_ = s.client.CallEvent(ctx, "messages.sendMessageEventAnswer", messageParams)
	return nil
}

// FindUser - Получаем пользователя в нашей системе
func (s *Service) FindUser(ctx context.Context, userID int) (*domain.User, error) {
	user, err := s.userRepository.FindByVkID(ctx, s.userRepository.Pool(), userID)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			s.logger.Error("DB Query timed out waiting for user")
		}
		return nil, fmt.Errorf("[FindUser] user not found %w", err)
	}

	return user, err
}

// UpdateState - обновлеяем состояние пользователя, на котором моменте он находится
func (s *Service) UpdateState(ctx context.Context, vkUserID int, state enums.State) error {
	err := s.userRepository.UpdateUserState(ctx, s.userRepository.Pool(), vkUserID, state)
	if err != nil {
		return fmt.Errorf("[UpdateState] update user state: %w", err)
	}

	return nil
}

func (s *Service) UpdateTmpData(ctx context.Context, vkUserID int, data domain.TempData) error {
	err := s.userRepository.UpdateUserTempData(ctx, s.userRepository.Pool(), vkUserID, data)
	if err != nil {
		return fmt.Errorf("[UpdateTmpData]: DB Query timed out waiting for user: %w", err)
	}

	return nil
}

// AddUser - Добавление пользователя в нашу систему
func (s *Service) AddUser(ctx context.Context, FromID int) error {
	userVk, err := s.client.GetUser(ctx, FromID)
	if err != nil {
		return fmt.Errorf("[AddUser] get user: %w", err)
	}

	now := time.Now()
	user := &domain.User{
		ID:        uuid.New(),
		VkID:      userVk.ID,
		FirstName: userVk.FirstName,
		LastName:  userVk.LastName,
		Role:      "Customer",
		CreatedAt: now,
		UpdatedAt: now,
	}

	if userVk.Contacts != nil {
		user.Phone = userVk.Contacts.MobilePhone
	}

	err = s.userRepository.Create(ctx, s.userRepository.Pool(), user)
	if err != nil {
		return fmt.Errorf("[AddUser] create user: %w", err)
	}

	return nil
}

// AddCar - Добавление авто
func (s *Service) AddCar(ctx context.Context, q database.Querier, FromID int) (*domain.Car, error) {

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

	return car, nil
}

// FindCar - Получение авто по пользователю
func (s *Service) FindCar(ctx context.Context, FromID uuid.UUID) (*domain.Car, error) {
	car, err := s.carRepository.FindByUserID(ctx, s.carRepository.Pool(), FromID)
	if err != nil {
		return nil, fmt.Errorf("[FindCar]: DB Query timed out waiting for car: %w", err)
	}

	return car, nil
}

// SaveCar - сохранение авто
func (s *Service) SaveCar(ctx context.Context, FromID int) (*domain.Car, error) {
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

func (s *Service) ResetKeyboard(ctx context.Context, userID, peerID int) error {

	keyboard := &dto.Keyboard{
		Inline: false,
		Buttons: [][]dto.Button{
			{
				{
					Action: dto.Action{
						Type:    "text",
						Label:   "Начать",
						Payload: helpers.MakePayload(map[string]string{"command": enums.Start.String()}),
					},
				},
			},
		},
	}

	params := dto.MessageParams{
		UserID:   userID,
		PeerID:   peerID,
		Message:  "сброс",
		RandomID: 0,
		V:        s.config.VKApiVersion,
		Keyboard: keyboard,
	}

	err := s.client.Call(ctx, "messages.send", params)
	return err
}
