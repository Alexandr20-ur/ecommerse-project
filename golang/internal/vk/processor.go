package vk

import (
	"context"
	"ecommerce/internal/vk/domain"
	"ecommerce/internal/vk/enums"
	"ecommerce/internal/vk/handlers"
	"ecommerce/internal/vk/services"
	"ecommerce/pkg/log"
	"ecommerce/pkg/vk/dto"
	"fmt"
)

// processorUserService — пользовательские операции процессора (поиск, стейт, сообщения, event answer).
type processorUserService interface {
	FindUser(ctx context.Context, userID int) (*domain.User, error)
	UpdateState(ctx context.Context, vkUserID int, state enums.State) error
	SendMessage(ctx context.Context, userID, peerID int, text string, keyboard *dto.Keyboard) error
	SendMessageEventAnswer(ctx context.Context, eventID string, userID, peerID int, data *dto.EventData) error
}

type Processor struct {
	logger         *log.Logger
	userService    processorUserService
	carHandler     *handlers.CarHandler
	userHandler    *handlers.UserHandler
	bookingHandler *handlers.BookingHandler
	adminHandler   *handlers.AdminHandler
}

type stateHandler func(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error
type actionHandler func(ctx context.Context, event *dto.MessageEventObject) error

func NewProcessor(
	logger *log.Logger,
	userService *services.UserService,
	carHandler *handlers.CarHandler,
	userHandler *handlers.UserHandler,
	bookingHandler *handlers.BookingHandler,
	adminHandler *handlers.AdminHandler,
) *Processor {
	return &Processor{
		logger:         logger,
		userService:    userService,
		carHandler:     carHandler,
		userHandler:    userHandler,
		bookingHandler: bookingHandler,
		adminHandler:   adminHandler,
	}
}

func (p *Processor) stateHandlers() map[enums.State]stateHandler {
	return map[enums.State]stateHandler{
		enums.Idle:              p.userHandler.HandleIdle,
		enums.RegPlate:          p.carHandler.HandleRegPlate,
		enums.RegBrand:          p.carHandler.HandleRegBrand,
		enums.RegModel:          p.carHandler.HandleRegModel,
		enums.RegYear:           p.carHandler.HandleRegYear,
		enums.RegMileage:        p.carHandler.HandleRegMileage,
		enums.EditPlate:         p.carHandler.HandleEditPlate,
		enums.EditBrand:         p.carHandler.HandleEditBrand,
		enums.EditModel:         p.carHandler.HandleEditModel,
		enums.EditYear:          p.carHandler.HandleEditYear,
		enums.EditMileage:       p.carHandler.HandleEditMileage,
		enums.BookingSelectSlot: p.bookingHandler.HandleBookingSelectSlot,
		enums.BookingWorkText:   p.bookingHandler.HandleBookingWorkText,
		enums.AdminMessageUser:  p.requireAdminState(p.adminHandler.HandleAdminMessageUser),
		enums.AdminActWork:      p.requireAdminState(p.adminHandler.HandleActWorkLine),
		enums.AdminActPart:      p.requireAdminState(p.adminHandler.HandleActPartLine),
		enums.AdminActReceipt:   p.requireAdminState(p.adminHandler.HandleActReceiptPhoto),
	}
}

func (p *Processor) actionHandlers() map[enums.Action]actionHandler {
	return map[enums.Action]actionHandler{
		enums.Register:             p.carHandler.HandleRegister,
		enums.SaveCar:              p.carHandler.HandleSaveCar,
		enums.ShowCar:              p.carHandler.HandleShowCar,
		enums.SignUp:               p.bookingHandler.HandleSignUp,
		enums.BookSlot:             p.bookingHandler.HandleBookSlot,
		enums.BookCustom:           p.bookingHandler.HandleBookCustom,
		enums.SelectWorkOil:        p.bookingHandler.HandleSelectWorkOil,
		enums.SelectWorkInspection: p.bookingHandler.HandleSelectWorkInspection,
		enums.SelectWorkCustom:     p.bookingHandler.HandleSelectWorkCustom,
		enums.ShowHome:       p.userHandler.HandleShowHome,
		enums.ShowActs:       p.userHandler.HandleShowActs,
		enums.DownloadActPDF: p.userHandler.HandleDownloadActPDF,

		enums.AdminBookingsToday:    p.requireAdmin(p.adminHandler.HandleBookingsToday),
		enums.AdminBookingsUpcoming: p.requireAdmin(p.adminHandler.HandleBookingsUpcoming),
		enums.AdminFreeSlots:        p.requireAdmin(p.adminHandler.HandleFreeSlots),
		enums.AdminOpenBooking:      p.requireAdmin(p.adminHandler.HandleOpenBooking),
		enums.AdminConfirm:          p.requireAdmin(p.adminHandler.HandleConfirm),
		enums.AdminCancel:           p.requireAdmin(p.adminHandler.HandleCancel),
		enums.AdminMessage:          p.requireAdmin(p.adminHandler.HandleMessage),
		enums.AdminComplete:         p.requireAdmin(p.adminHandler.HandleComplete),
		enums.AdminActDoneWorks:     p.requireAdmin(p.adminHandler.HandleActDoneWorks),
		enums.AdminActDoneParts:     p.requireAdmin(p.adminHandler.HandleActDoneParts),
		enums.AdminActSkipParts:     p.requireAdmin(p.adminHandler.HandleActSkipParts),
		enums.AdminActSkipReceipt:   p.requireAdmin(p.adminHandler.HandleActSkipReceipt),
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
		err := p.userHandler.HandleStart(ctx, msg)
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
	if msg.Text == "/start" || msg.Text == "Начать" {
		return p.userHandler.HandleStart(ctx, msg)
	}

	user, err := p.userService.FindUser(ctx, msg.FromID)
	if err != nil {
		p.logger.Error("handleText: Failed find user")
		err = p.userService.SendMessage(ctx, msg.FromID, msg.PeerID, "Произошла ошибка, попробуйте позже.", nil)
		if err != nil {
			return fmt.Errorf("handleText: Failed send message to user: %w", err)
		}
		return nil
	}

	handle, ok := p.stateHandlers()[user.State]
	if !ok {
		p.logger.Warn("handleState: unknown state: " + user.State.String())
		return p.userService.SendMessage(ctx, msg.FromID, msg.PeerID, "Что-то пошло не так. Напишите /start", nil)
	}

	if err = handle(ctx, msg, user); err != nil {
		p.logger.Error("handleText: Failed handle state ")
		return fmt.Errorf("handleText: Failed handle state: %w", err)
	}
	return nil
}

func (p *Processor) requireAdmin(h actionHandler) actionHandler {
	return func(ctx context.Context, event *dto.MessageEventObject) error {
		user, err := p.userService.FindUser(ctx, event.UserID)
		if err != nil || !user.IsAdmin() {
			return p.userService.SendMessage(ctx, event.UserID, event.PeerID,
				"Недостаточно прав.", nil)
		}
		return h(ctx, event)
	}
}

func (p *Processor) requireAdminState(h stateHandler) stateHandler {
	return func(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
		if !user.IsAdmin() {
			_ = p.userService.UpdateState(ctx, user.VkID, enums.Idle)
			return p.userService.SendMessage(ctx, msg.FromID, msg.PeerID,
				"Недостаточно прав.", nil)
		}
		return h(ctx, msg, user)
	}
}
