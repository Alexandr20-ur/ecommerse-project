package vk

import (
	"context"
	"ecommerce/internal/vk/domain"
	"ecommerce/internal/vk/enums"
	"ecommerce/pkg/vk/dto"
	"ecommerce/pkg/vk/helpers"
	"fmt"
)

// handleStart - Обработка первичного сообщения
func (p *Processor) handleStart(ctx context.Context, msg *dto.MessageDetails) error {
	p.logger.Info(fmt.Sprintf("User started bot %d", msg.FromID))

	user, err := p.service.FindUser(ctx, msg.FromID)
	if err != nil {
		return fmt.Errorf("[HandleStart]: user not found :id %d : %w", msg.FromID, err)
	}

	if user == nil {
		p.logger.Info("Adding a user to the database")
		err = p.service.AddUser(ctx, msg.FromID)
		if err != nil {
			return fmt.Errorf("[HandleStart]: failed to add user: %w", err)
		}

		return p.sendWelcome(ctx, msg.FromID, msg.PeerID)
	}

	car, err := p.service.FindCar(ctx, user.ID)
	if err != nil {
		return fmt.Errorf("[HandleStart]: car not found: %w", err)
	}

	if car == nil {
		return p.sendWelcome(ctx, msg.FromID, msg.PeerID)
	}

	return p.sendCar(ctx, msg.FromID, msg.PeerID, car)
}

// handleShowActs - Отображаем список актов
func (p *Processor) handleShowActs(ctx context.Context, msg dto.MessageDetails) error {
	// Здесь вы бы достали акты из БД и отправили их
	return p.service.SendMessage(ctx, msg.FromID, msg.PeerID, "Загружаю историю актов...", nil)
}

// handleRegister - обработчик регистрации
func (p *Processor) handleRegister(ctx context.Context, event *dto.MessageEventObject) error {

	user, err := p.service.FindUser(ctx, event.UserID)
	if err != nil {
		return fmt.Errorf("[HandleRegister]: user not found :id %d : %w", event.UserID, err)
	}

	err = p.service.UpdateState(ctx, user.VkID, enums.RegPlate)
	if err != nil {
		return fmt.Errorf("[HandleRegister]: failed to update state: %w", err)
	}

	err = p.service.SendMessage(
		ctx,
		event.UserID,
		event.PeerID,
		"Введите пожалуйста гос. номер авто: ",
		nil,
	)
	if err != nil {
		return fmt.Errorf("[HandleRegister]: failed to send message: %w", err)
	}

	return nil
}

// handleSaveCar - Сохраняем авто для пользователя
func (p *Processor) handleSaveCar(ctx context.Context, event *dto.MessageEventObject) error {

	car, err := p.service.SaveCar(ctx, event.UserID)
	if err != nil {
		return fmt.Errorf("[HandleSaveCar]: failed to save car: %w", err)
	}

	return p.sendCar(ctx, event.UserID, event.PeerID, car)
}

// sendWelcome - Кнопка регистрации авто
func (p *Processor) sendWelcome(ctx context.Context, FromID, PeerID int) error {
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

	err := p.service.SendMessage(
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

// sendCar - Отправка карточки машины
func (p *Processor) sendCar(ctx context.Context, FromID, PeerID int, car *domain.Car) error {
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
	err := p.SendTemplate(
		ctx,
		FromID,
		PeerID,
		"car_card.tmpl",
		car,
		keyboard,
	)
	if err != nil {
		p.logger.Error("[handleSaveCar] Error sending template: " + err.Error())
	}

	return nil
}
