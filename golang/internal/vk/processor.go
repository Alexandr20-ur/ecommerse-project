package vk

import (
	"context"
	"ecommerce/internal/vk/enums"
	"ecommerce/pkg/log"
	"ecommerce/pkg/vk/dto"
	"ecommerce/pkg/vk/templates"
	"fmt"
)

type Processor struct {
	logger  *log.Logger
	service *Service
	tmpl    *templates.Renderer
}

func NewProcessor(logger *log.Logger, service *Service, tmpl *templates.Renderer) *Processor {
	return &Processor{
		logger:  logger,
		service: service,
		tmpl:    tmpl,
	}
}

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
	payload := &event.Payload

	switch payload.Action {
	case enums.Register:
		p.logger.Info("Received register event")
		err := p.handleRegister(ctx, event)
		if err != nil {
			return fmt.Errorf("[ProcessMessageEvent] Error register event: %w", err)
		}
	case enums.SaveCar:
		p.logger.Info("Received save car event")
		err := p.handleSaveCar(ctx, event)
		if err != nil {
			return fmt.Errorf("[ProcessMessageEvent] Error save car event: %w", err)
		}
	}

	return nil
}

func (p *Processor) handleText(ctx context.Context, msg *dto.MessageDetails) error {
	// Если пользователь просто написал текст (например, госномер)
	if msg.Text == "/start" || msg.Text == "Начать" {
		return p.handleStart(ctx, msg)
	}

	user, err := p.service.FindUser(ctx, msg.FromID)
	if err != nil {
		p.logger.Error("handleText: Failed find user")
		err = p.service.SendMessage(ctx, msg.FromID, msg.PeerID, "Произошла ошибка, попробуйте позже.", nil)
		if err != nil {
			return fmt.Errorf("handleText: Failed send message to user: %w", err)
		}
	}

	err = p.handleState(ctx, msg, user)

	if err != nil {
		p.logger.Error("handleText: Failed handle state ")
		return fmt.Errorf("handleText: Failed handle state: %w", err)
	}
	return nil
}

func (p *Processor) SendTemplate(ctx context.Context, userID, peerID int, name string, data any, kb *dto.Keyboard) error {
	text, err := p.tmpl.Render(name, data)
	if err != nil {
		return fmt.Errorf("SendTemplate(%s): %w", name, err)
	}
	return p.service.SendMessage(ctx, userID, peerID, text, kb)
}
