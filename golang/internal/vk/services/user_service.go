package services

import (
	"context"
	"ecommerce/internal/vk/domain"
	"ecommerce/internal/vk/enums"
	"ecommerce/internal/vk/repositories"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type UserService struct {
	*BaseService
	userRepository *repositories.UserRepository
}

// NewUserService - construct
func NewUserService(baseService *BaseService, userRepository *repositories.UserRepository) *UserService {
	return &UserService{
		BaseService:    baseService,
		userRepository: userRepository,
	}
}

// FindUser - Получаем пользователя в нашей системе
func (s *UserService) FindUser(ctx context.Context, userID int) (*domain.User, error) {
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
func (s *UserService) UpdateState(ctx context.Context, vkUserID int, state enums.State) error {
	err := s.userRepository.UpdateUserState(ctx, s.userRepository.Pool(), vkUserID, state)
	if err != nil {
		return fmt.Errorf("[UpdateState] update user state: %w", err)
	}

	return nil
}

// UpdateTmpData - обновление временных значений
func (s *UserService) UpdateTmpData(ctx context.Context, vkUserID int, data domain.TempData) error {
	err := s.userRepository.UpdateUserTempData(ctx, s.userRepository.Pool(), vkUserID, data)
	if err != nil {
		return fmt.Errorf("[UpdateTmpData]: DB Query timed out waiting for user: %w", err)
	}

	return nil
}

// AddUser - Добавление пользователя в нашу систему
func (s *UserService) AddUser(ctx context.Context, FromID int) error {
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
		Role:      domain.RoleClient,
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
