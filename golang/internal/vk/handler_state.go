package vk

import (
	"context"
	"ecommerce/internal/validation"
	"ecommerce/internal/vk/domain"
	"ecommerce/internal/vk/enums"
	"ecommerce/pkg/vk/dto"
	"ecommerce/pkg/vk/helpers"
	"fmt"
	"strconv"
)

// Обработчик главной
func (p *Processor) handleIdle(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	p.logger.Info("handleIdle: not implemented yet")
	return nil
}

// Регистрация(рег.номер)
func (p *Processor) handleRegPlate(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	plate := validation.NormalizePlate(msg.Text)

	if !validation.IsValidPlate(plate) {
		return p.userService.SendMessage(ctx, msg.FromID, msg.PeerID,
			"Похоже, это не госномер. Введите в формате А123БВ77 "+
				"(буквы только АВЕКМНОРСТУХ):", nil)
	}

	user.TempData.Set("reg_plate", plate)

	// Обновляем дату
	if err := p.userService.UpdateTmpData(ctx, user.VkID, user.TempData); err != nil {
		return fmt.Errorf("handleRegPlate(vk_id=%d): save temp_data: %w", user.VkID, err)
	}

	// Обновляем состояние пользователя
	if err := p.userService.UpdateState(ctx, user.VkID, enums.RegBrand); err != nil {
		return fmt.Errorf("handleRegPlate(vk_id=%d): update state: %w", user.VkID, err)
	}

	return p.carService.SendMessage(ctx, msg.FromID, msg.PeerID,
		"Отлично. Теперь введите марку авто:", nil)
}

// Регистрация(Марка авто)
func (p *Processor) handleRegBrand(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	brand := msg.Text

	// Обновляем дату
	user.TempData.Set("reg_brand", brand)
	if err := p.userService.UpdateTmpData(ctx, user.VkID, user.TempData); err != nil {
		return fmt.Errorf("handleRegBrand(vk_id=%d): save temp_data: %w", user.VkID, err)
	}

	// Обновляем состояние пользователя
	if err := p.userService.UpdateState(ctx, user.VkID, enums.RegModel); err != nil {
		return fmt.Errorf("handleRegBrand(vk_id=%d): update state: %w", user.VkID, err)
	}

	return p.carService.SendMessage(ctx, msg.FromID, msg.PeerID,
		"Отлично. Теперь введите модель авто:", nil)
}

// Регистрация(Модель авто)
func (p *Processor) handleRegModel(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	model := msg.Text

	// Обновляем дату
	user.TempData.Set("reg_model", model)
	if err := p.userService.UpdateTmpData(ctx, user.VkID, user.TempData); err != nil {
		return fmt.Errorf("handleRegModel(vk_id=%d): save temp_data: %w", user.VkID, err)
	}

	// Обновляем состояние пользователя
	if err := p.userService.UpdateState(ctx, user.VkID, enums.RegYear); err != nil {
		return fmt.Errorf("handleRegModel(vk_id=%d): update state: %w", user.VkID, err)
	}

	return p.carService.SendMessage(ctx, msg.FromID, msg.PeerID,
		"Отлично. Теперь введите год авто:", nil)
}

// Регистрация(Год выпуска авто)
func (p *Processor) handleRegYear(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	year := msg.Text

	// Обновляем дату
	user.TempData.Set("reg_year", year)
	if err := p.userService.UpdateTmpData(ctx, user.VkID, user.TempData); err != nil {
		return fmt.Errorf("handleRegYear(vk_id=%d): save temp_data: %w", user.VkID, err)
	}

	// Обновляем состояние пользователя
	if err := p.userService.UpdateState(ctx, user.VkID, enums.RegMileage); err != nil {
		return fmt.Errorf("handleRegYear(vk_id=%d): update state: %w", user.VkID, err)
	}

	return p.carService.SendMessage(ctx, msg.FromID, msg.PeerID,
		"Отлично. Теперь введите ваш пробег:", nil)
}

// Регистрация(Пробег авто)
func (p *Processor) handleRegMileage(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	mileageStr := msg.Text

	// Обновляем дату
	user.TempData.Set("reg_mileage", mileageStr)
	if err := p.userService.UpdateTmpData(ctx, user.VkID, user.TempData); err != nil {
		return fmt.Errorf("handleRegYear(vk_id=%d): save temp_data: %w", user.VkID, err)
	}

	// Обновляем состояние пользователя
	if err := p.userService.UpdateState(ctx, user.VkID, enums.RegisterCar); err != nil {
		return fmt.Errorf("handleRegYear(vk_id=%d): update state: %w", user.VkID, err)
	}

	keyboard := &dto.Keyboard{
		Inline: true,
		Buttons: [][]dto.Button{
			{
				{
					Action: dto.Action{
						Type:    "callback",
						Label:   "Завершить регистрацию!",
						Payload: helpers.MakePayload(map[string]string{"action": enums.SaveCar.String()}),
					},
				},
			},
		},
	}

	year, err := strconv.Atoi(user.TempData.Get("reg_year"))
	if err != nil {
		return fmt.Errorf("[handleRegMileage]: strconv reg_year: %w", err)
	}

	mileage, err := strconv.Atoi(mileageStr)
	if err != nil {
		return fmt.Errorf("[handleRegMileage]: strconv mileage: %w", err)
	}

	car := &domain.Car{
		Brand:        user.TempData.Get("reg_brand"),
		Model:        user.TempData.Get("reg_model"),
		LicensePlate: user.TempData.Get("reg_plate"),
		Year:         year,
		Mileage:      mileage,
	}

	return p.carService.SendTemplate(
		ctx,
		msg.FromID,
		msg.PeerID,
		"preview.tmpl",
		car,
		keyboard,
	)
}

// ---------- Edit ----------

func (p *Processor) handleEditPlate(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	p.logger.Info("handleEditPlate: not implemented yet")
	return nil
}

func (p *Processor) handleEditBrand(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	p.logger.Info("handleEditBrand: not implemented yet")
	return nil
}

func (p *Processor) handleEditModel(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	p.logger.Info("handleEditModel: not implemented yet")
	return nil
}

func (p *Processor) handleEditYear(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	p.logger.Info("handleEditYear: not implemented yet")
	return nil
}

func (p *Processor) handleEditMileage(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	p.logger.Info("handleEditMileage: not implemented yet")
	return nil
}
