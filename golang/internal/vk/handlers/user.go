package handlers

import (
	"context"
	"ecommerce/internal/vk/domain"
	"ecommerce/pkg/log"
	"ecommerce/pkg/vk/dto"
	"fmt"

	"github.com/google/uuid"
)

// HomeScreen — экран главной / welcome / сообщения.
type HomeScreen interface {
	SendHome(ctx context.Context, vkUserID, peerID int) error
	SendWelcome(ctx context.Context, fromID, peerID int) error
	SendMessage(ctx context.Context, userID, peerID int, text string, keyboard *dto.Keyboard) error
}

// UserLookup — поиск/создание пользователя.
type UserLookup interface {
	FindUser(ctx context.Context, userID int) (*domain.User, error)
	AddUser(ctx context.Context, fromID int) error
}

// UserCarLookup — авто пользователя.
type UserCarLookup interface {
	FindCar(ctx context.Context, userID uuid.UUID) (*domain.Car, error)
}

type UserHandler struct {
	logger      *log.Logger
	userService UserLookup
	carService  UserCarLookup
	homeService HomeScreen
}

func NewUserHandler(
	logger *log.Logger,
	userService UserLookup,
	carService UserCarLookup,
	homeService HomeScreen,
) *UserHandler {
	return &UserHandler{
		logger:      logger,
		userService: userService,
		carService:  carService,
		homeService: homeService,
	}
}

// HandleStart — /start или кнопка «Начать»: онбординг или главная.
func (h *UserHandler) HandleStart(ctx context.Context, msg *dto.MessageDetails) error {
	h.logger.Info(fmt.Sprintf("User started bot %d", msg.FromID))

	user, err := h.userService.FindUser(ctx, msg.FromID)
	if err != nil {
		h.logger.Info("Adding a user to the database")
		if addErr := h.userService.AddUser(ctx, msg.FromID); addErr != nil {
			return fmt.Errorf("[HandleStart]: failed to add user: %w", addErr)
		}
		return h.homeService.SendWelcome(ctx, msg.FromID, msg.PeerID)
	}

	if _, err := h.carService.FindCar(ctx, user.ID); err != nil {
		return h.homeService.SendWelcome(ctx, msg.FromID, msg.PeerID)
	}

	return h.homeService.SendHome(ctx, msg.FromID, msg.PeerID)
}

// HandleShowHome — callback «На главную».
func (h *UserHandler) HandleShowHome(ctx context.Context, event *dto.MessageEventObject) error {
	return h.homeService.SendHome(ctx, event.UserID, event.PeerID)
}

// HandleShowActs — заглушка списка актов.
func (h *UserHandler) HandleShowActs(ctx context.Context, event *dto.MessageEventObject) error {
	return h.homeService.SendMessage(ctx, event.UserID, event.PeerID,
		"История актов скоро будет доступна. Напишите /start, чтобы вернуться на главную.", nil)
}

// HandleIdle — пользователь в idle написал текст: возвращаем на главную.
func (h *UserHandler) HandleIdle(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	return h.homeService.SendHome(ctx, msg.FromID, msg.PeerID)
}
