package handlers

import (
	"context"
	"ecommerce/internal/vk/domain"
	"ecommerce/pkg/log"
	"ecommerce/pkg/vk/dto"
	"fmt"
	"strings"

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

// UserActsService — список актов и выдача PDF.
type UserActsService interface {
	ListForUser(ctx context.Context, vkUserID int) ([]domain.ActListItem, error)
	BuildActsKeyboard(acts []domain.ActListItem) *dto.Keyboard
	SendActPDFToUser(ctx context.Context, vkUserID int, actID uuid.UUID) error
}

type UserHandler struct {
	logger      *log.Logger
	userService UserLookup
	carService  UserCarLookup
	homeService HomeScreen
	actService  UserActsService
}

func NewUserHandler(
	logger *log.Logger,
	userService UserLookup,
	carService UserCarLookup,
	homeService HomeScreen,
	actService UserActsService,
) *UserHandler {
	return &UserHandler{
		logger:      logger,
		userService: userService,
		carService:  carService,
		homeService: homeService,
		actService:  actService,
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

// HandleShowActs — список актов клиента.
func (h *UserHandler) HandleShowActs(ctx context.Context, event *dto.MessageEventObject) error {
	if h.actService == nil {
		return h.homeService.SendMessage(ctx, event.UserID, event.PeerID,
			"История актов временно недоступна.", nil)
	}
	acts, err := h.actService.ListForUser(ctx, event.UserID)
	if err != nil {
		return fmt.Errorf("[HandleShowActs]: %w", err)
	}
	if len(acts) == 0 {
		return h.homeService.SendMessage(ctx, event.UserID, event.PeerID,
			"Пока нет актов. Они появятся после визита в сервис.", nil)
	}

	var b strings.Builder
	b.WriteString("Ваши акты:\n")
	for _, a := range acts {
		b.WriteString("• ")
		b.WriteString(a.Display())
		b.WriteByte('\n')
	}
	b.WriteString("\nВыберите акт, чтобы скачать PDF:")
	return h.homeService.SendMessage(ctx, event.UserID, event.PeerID, b.String(), h.actService.BuildActsKeyboard(acts))
}

// HandleDownloadActPDF — отправка PDF акта документом в диалог.
func (h *UserHandler) HandleDownloadActPDF(ctx context.Context, event *dto.MessageEventObject) error {
	if h.actService == nil || event.Payload.ID == "" {
		return h.homeService.SendMessage(ctx, event.UserID, event.PeerID, "Акт не найден.", nil)
	}
	id, err := uuid.Parse(event.Payload.ID)
	if err != nil {
		return h.homeService.SendMessage(ctx, event.UserID, event.PeerID, "Некорректный акт.", nil)
	}
	if err := h.actService.SendActPDFToUser(ctx, event.UserID, id); err != nil {
		h.logger.Error("[HandleDownloadActPDF] " + err.Error())
		return h.homeService.SendMessage(ctx, event.UserID, event.PeerID,
			"Не удалось отправить PDF. Попробуйте позже.", nil)
	}
	return nil
}

// HandleIdle — пользователь в idle написал текст: возвращаем на главную.
func (h *UserHandler) HandleIdle(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	return h.homeService.SendHome(ctx, msg.FromID, msg.PeerID)
}
