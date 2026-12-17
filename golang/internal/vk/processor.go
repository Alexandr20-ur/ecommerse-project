package vk

import (
	"context"
	"ecommerce/internal/vk/domain"
	"ecommerce/internal/vk/enums"
	"ecommerce/internal/vk/handlers"
	"ecommerce/internal/vk/services"
	"ecommerce/pkg/log"
	"ecommerce/pkg/vk/dto"
	"ecommerce/pkg/vk/templates"
	"fmt"
)

type Processor struct {
	logger         *log.Logger
	userService    *services.UserService
	carService     *services.CarService
	tmpl           *templates.Renderer
	carHandler     *handlers.CarHandler
	userHandler    *handlers.UserHandler
	bookingHandler *handlers.BookingHandler
}

type stateHandler func(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error

func (p *Processor) stateHandlers() map[enums.State]stateHandler {
	return map[enums.State]stateHandler{
		enums.Idle:              p.handleIdle,
		enums.RegPlate:          p.handleRegPlate,
		enums.RegBrand:          p.handleRegBrand,
		enums.RegModel:          p.handleRegModel,
		enums.RegYear:           p.handleRegYear,
		enums.RegMileage:        p.handleRegMileage,
		enums.EditPlate:         p.handleEditPlate,
		enums.EditBrand:         p.handleEditBrand,
		enums.EditModel:         p.handleEditModel,
		enums.EditYear:          p.handleEditYear,
		enums.EditMileage:       p.handleEditMileage,
		enums.BookingSelectSlot: p.bookingHandler.HandleBookingSelectSlot,
	}
}

type actionHandler func(ctx context.Context, event *dto.MessageEventObject) error

func (p *Processor) actionHandlers() map[enums.Action]actionHandler {
	return map[enums.Action]actionHandler{
		enums.Register:   p.carHandler.HandleRegister,
		enums.SaveCar:    p.carHandler.HandleSaveCar,
		enums.SignUp:     p.bookingHandler.HandleSignUp,
		enums.BookSlot:   p.bookingHandler.HandleBookSlot,
		enums.BookCustom: p.bookingHandler.HandleBookCustom,
	}
}

func NewProcessor(
	logger *log.Logger,
	userService *services.UserService,
	carService *services.CarService,
	tmpl *templates.Renderer,
	carHandler *handlers.CarHandler,
	userHandler *handlers.UserHandler,
	bookingHandler *handlers.BookingHandler,
) *Processor {
	return &Processor{
		logger:         logger,
		userService:    userService,
		carService:     carService,
		tmpl:           tmpl,
		carHandler:     carHandler,
		userHandler:    userHandler,
		bookingHandler: bookingHandler,
	}
}

// ProcessNewMessage - Обработка входящих сообщений
func (p *Processor) ProcessNewMessage(ctx context.Context, msg *dto.MessageDetails) error {
	payload := msg.Payload
	if payload == nil {
		err := p.handleText(ctx, msg)
		if err != nil {
			p.logger.Error("Error send message for Vk " + err.Error())
			return err
		}
	} else {
		err := p.handleStart(ctx, msg)
		if err != nil {
			p.logger.Error("Error send message for Vk " + err.Error())
			return err
		}
	}

	return nil
}

// ProcessMessageEvent - обработчик эвентов
func (p *Processor) ProcessMessageEvent(ctx context.Context, event *dto.MessageEventObject) error {

	if err := p.userService.SendMessageEventAnswer(ctx, event.EventID, event.UserID, event.PeerID, nil); err != nil {
		return fmt.Errorf("error sending message event: %w", err)
	}

	action := event.Payload.Action
	h, ok := p.actionHandlers()[action]
	if !ok {
		return fmt.Errorf("invalid action type: %s", action)
	}

	p.logger.Info(fmt.Sprintf("ProcessMessageEvent action: %s", action))
	return h(ctx, event)
}

func (p *Processor) handleText(ctx context.Context, msg *dto.MessageDetails) error {
	// Если пользователь просто написал текст (например, госномер)
	if msg.Text == "/start" || msg.Text == "Начать" {
		return p.handleStart(ctx, msg)
	}

	user, err := p.userService.FindUser(ctx, msg.FromID)
	if err != nil {
		p.logger.Error("handleText: Failed find user")
		err = p.userService.SendMessage(ctx, msg.FromID, msg.PeerID, "Произошла ошибка, попробуйте позже.", nil)
		if err != nil {
			return fmt.Errorf("handleText: Failed send message to user: %w", err)
		}
	}

	state := user.State
	handle, ok := p.stateHandlers()[state]
	if !ok {
		p.logger.Warn("handleState: unknown state: " + state.String())
		return p.userService.SendMessage(ctx, msg.FromID, msg.PeerID, "Что-то пошло не так. Напишите /start", nil)
	}

	err = handle(ctx, msg, user)

	if err != nil {
		p.logger.Error("handleText: Failed handle state ")
		return fmt.Errorf("handleText: Failed handle state: %w", err)
	}
	return nil
}

// handleStart - Обработка первичного сообщения
func (p *Processor) handleStart(ctx context.Context, msg *dto.MessageDetails) error {
	p.logger.Info(fmt.Sprintf("User started bot %d", msg.FromID))

	user, err := p.userService.FindUser(ctx, msg.FromID)
	if err != nil {
		return fmt.Errorf("[HandleStart]: user not found :id %d : %w", msg.FromID, err)
	}

	if user == nil {
		p.logger.Info("Adding a user to the database")
		err = p.userService.AddUser(ctx, msg.FromID)
		if err != nil {
			return fmt.Errorf("[HandleStart]: failed to add user: %w", err)
		}

		return p.userService.SendWelcome(ctx, msg.FromID, msg.PeerID)
	}

	car, err := p.carService.FindCar(ctx, user.ID)
	if err != nil {
		return fmt.Errorf("[HandleStart]: car not found: %w", err)
	}

	if car == nil {
		return p.userService.SendWelcome(ctx, msg.FromID, msg.PeerID)
	}

	return p.carService.SendCar(ctx, msg.FromID, msg.PeerID, car)
}
