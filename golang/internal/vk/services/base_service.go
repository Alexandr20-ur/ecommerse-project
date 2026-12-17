package services

import (
	"context"
	"ecommerce/internal/config"
	"ecommerce/internal/vk/domain"
	"ecommerce/internal/vk/enums"
	"ecommerce/pkg/log"
	vkClient "ecommerce/pkg/vk/client"
	"ecommerce/pkg/vk/dto"
	"ecommerce/pkg/vk/helpers"
	"ecommerce/pkg/vk/templates"
	"fmt"
)

type BaseService struct {
	logger *log.Logger
	client *vkClient.Client
	config *config.VKConfig
	tmpl   *templates.Renderer
}

func NewBaseService(
	logger *log.Logger,
	client *vkClient.Client,
	config *config.VKConfig,
	tmpl *templates.Renderer,
) *BaseService {
	return &BaseService{
		logger,
		client,
		config,
		tmpl,
	}
}

// SendMessage Выполняем отправку сообщений
func (s *BaseService) SendMessage(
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
func (s *BaseService) SendMessageEventAnswer(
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

// ResetKeyboard - сбрасываем клавиаутуру
func (s *BaseService) ResetKeyboard(ctx context.Context, userID, peerID int) error {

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

// SendTemplate - Отправка по шаблону
func (s *BaseService) SendTemplate(ctx context.Context, userID, peerID int, name string, data any, kb *dto.Keyboard) error {
	text, err := s.tmpl.Render(name, data)
	if err != nil {
		return fmt.Errorf("SendTemplate(%s): %w", name, err)
	}
	return s.SendMessage(ctx, userID, peerID, text, kb)
}

// SendWelcome - Кнопка регистрации авто
func (s *BaseService) SendWelcome(ctx context.Context, FromID, PeerID int) error {
	keyboard := &dto.Keyboard{
		Inline: true,
		Buttons: [][]dto.Button{
			{
				{
					Action: dto.Action{
						Type:    "callback",
						Label:   "✏️ Регистрация",
						Payload: helpers.MakePayload(map[string]string{"action": enums.Register.String()}),
					},
				},
			},
		},
	}

	err := s.SendMessage(
		ctx,
		FromID,
		PeerID,
		"Привет! Я бот АвтоМастер. Давайте зарегистрируем авто.",
		keyboard,
	)

	if err != nil {
		return fmt.Errorf("[HandleStart]: failed to send message: %w", err)
	}

	return nil
}

// SendCar - Отправка карточки машины
func (s *BaseService) SendCar(ctx context.Context, FromID, PeerID int, car *domain.Car) error {
	keyboard := &dto.Keyboard{
		Inline: true,
		Buttons: [][]dto.Button{
			{
				{
					Action: dto.Action{
						Type:    "callback",
						Label:   "✏️ Изменить",
						Payload: helpers.MakePayload(map[string]string{"action": enums.EditCar.String()}),
					},
				},
				{
					Action: dto.Action{
						Type:    "callback",
						Label:   "📄 Акты",
						Payload: helpers.MakePayload(map[string]string{"action": enums.ShowActs.String()}),
					},
				},
			},
			{
				{
					Action: dto.Action{
						Type:    "callback",
						Label:   "Записть на ТО",
						Payload: helpers.MakePayload(map[string]string{"action": enums.SignUp.String()}),
					},
				},
			},
		},
	}

	// 3. Отправляем карточку
	// Передаем реальную машину, а не пустую структуру
	err := s.SendTemplate(
		ctx,
		FromID,
		PeerID,
		"car_card.tmpl",
		car,
		keyboard,
	)
	if err != nil {
		s.logger.Error("[handleSaveCar] Error sending template: " + err.Error())
	}

	return nil
}
