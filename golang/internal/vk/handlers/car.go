package handlers

import (
	"context"
	"ecommerce/internal/validation"
	"ecommerce/internal/vk/domain"
	"ecommerce/internal/vk/enums"
	"ecommerce/internal/vk/services"
	"ecommerce/pkg/log"
	"ecommerce/pkg/vk/dto"
	"ecommerce/pkg/vk/helpers"
	"fmt"
	"strconv"
)

// CarHomeSender — возврат на главную после сохранения авто.
type CarHomeSender interface {
	SendHome(ctx context.Context, vkUserID, peerID int) error
}

type CarHandler struct {
	logger      *log.Logger
	userService *services.UserService
	carService  *services.CarService
	homeService CarHomeSender
}

func NewCarHandler(
	logger *log.Logger,
	userService *services.UserService,
	carService *services.CarService,
	homeService CarHomeSender,
) *CarHandler {
	return &CarHandler{
		logger:      logger,
		userService: userService,
		carService:  carService,
		homeService: homeService,
	}
}

// HandleRegister - обработчик регистрации
func (h *CarHandler) HandleRegister(ctx context.Context, event *dto.MessageEventObject) error {

	user, err := h.userService.FindUser(ctx, event.UserID)
	if err != nil {
		return fmt.Errorf("[HandleRegister]: user not found :id %d : %w", event.UserID, err)
	}

	err = h.userService.UpdateState(ctx, user.VkID, enums.RegPlate)
	if err != nil {
		return fmt.Errorf("[HandleRegister]: failed to update state: %w", err)
	}

	err = h.userService.SendMessage(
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

// HandleRegPlate — шаг регистрации: госномер.
func (h *CarHandler) HandleRegPlate(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	plate := validation.NormalizePlate(msg.Text)

	if !validation.IsValidPlate(plate) {
		return h.userService.SendMessage(ctx, msg.FromID, msg.PeerID,
			"Похоже, это не госномер. Введите в формате А123БВ77 "+
				"(буквы только АВЕКМНОРСТУХ):", nil)
	}

	user.TempData.Set("reg_plate", plate)

	// Обновляем дату
	if err := h.userService.UpdateTmpData(ctx, user.VkID, user.TempData); err != nil {
		return fmt.Errorf("handleRegPlate(vk_id=%d): save temp_data: %w", user.VkID, err)
	}

	// Обновляем состояние пользователя
	if err := h.userService.UpdateState(ctx, user.VkID, enums.RegBrand); err != nil {
		return fmt.Errorf("handleRegPlate(vk_id=%d): update state: %w", user.VkID, err)
	}

	return h.userService.SendMessage(ctx, msg.FromID, msg.PeerID,
		"Отлично. Теперь введите марку авто:", nil)
}

// HandleRegBrand — шаг регистрации: марка.
func (h *CarHandler) HandleRegBrand(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	brand := msg.Text

	// Обновляем дату
	user.TempData.Set("reg_brand", brand)
	if err := h.userService.UpdateTmpData(ctx, user.VkID, user.TempData); err != nil {
		return fmt.Errorf("handleRegBrand(vk_id=%d): save temp_data: %w", user.VkID, err)
	}

	// Обновляем состояние пользователя
	if err := h.userService.UpdateState(ctx, user.VkID, enums.RegModel); err != nil {
		return fmt.Errorf("handleRegBrand(vk_id=%d): update state: %w", user.VkID, err)
	}

	return h.userService.SendMessage(ctx, msg.FromID, msg.PeerID,
		"Отлично. Теперь введите модель авто:", nil)
}

// HandleRegModel — шаг регистрации: модель.
func (h *CarHandler) HandleRegModel(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	model := msg.Text

	// Обновляем дату
	user.TempData.Set("reg_model", model)
	if err := h.userService.UpdateTmpData(ctx, user.VkID, user.TempData); err != nil {
		return fmt.Errorf("handleRegModel(vk_id=%d): save temp_data: %w", user.VkID, err)
	}

	// Обновляем состояние пользователя
	if err := h.userService.UpdateState(ctx, user.VkID, enums.RegYear); err != nil {
		return fmt.Errorf("handleRegModel(vk_id=%d): update state: %w", user.VkID, err)
	}

	return h.userService.SendMessage(ctx, msg.FromID, msg.PeerID,
		"Отлично. Теперь введите год авто:", nil)
}

// HandleRegYear — шаг регистрации: год.
func (h *CarHandler) HandleRegYear(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	year := msg.Text

	// Обновляем дату
	user.TempData.Set("reg_year", year)
	if err := h.userService.UpdateTmpData(ctx, user.VkID, user.TempData); err != nil {
		return fmt.Errorf("handleRegYear(vk_id=%d): save temp_data: %w", user.VkID, err)
	}

	// Обновляем состояние пользователя
	if err := h.userService.UpdateState(ctx, user.VkID, enums.RegMileage); err != nil {
		return fmt.Errorf("handleRegYear(vk_id=%d): update state: %w", user.VkID, err)
	}

	return h.userService.SendMessage(ctx, msg.FromID, msg.PeerID,
		"Отлично. Теперь введите ваш пробег:", nil)
}

// HandleRegMileage — шаг регистрации: пробег + preview.
func (h *CarHandler) HandleRegMileage(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	mileageStr := msg.Text

	// Обновляем дату
	user.TempData.Set("reg_mileage", mileageStr)
	if err := h.userService.UpdateTmpData(ctx, user.VkID, user.TempData); err != nil {
		return fmt.Errorf("handleRegYear(vk_id=%d): save temp_data: %w", user.VkID, err)
	}

	// Обновляем состояние пользователя
	if err := h.userService.UpdateState(ctx, user.VkID, enums.RegisterCar); err != nil {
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

	return h.userService.SendTemplate(
		ctx,
		msg.FromID,
		msg.PeerID,
		"preview.tmpl",
		car,
		keyboard,
	)
}

// ---------- Edit (stubs) ----------

// HandleEditPlate — шаг редактирования госномера (заглушка).
func (h *CarHandler) HandleEditPlate(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	h.logger.Info("HandleEditPlate: not implemented yet")
	return nil
}

// HandleEditBrand — шаг редактирования марки (заглушка).
func (h *CarHandler) HandleEditBrand(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	h.logger.Info("HandleEditBrand: not implemented yet")
	return nil
}

// HandleEditModel — шаг редактирования модели (заглушка).
func (h *CarHandler) HandleEditModel(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	h.logger.Info("HandleEditModel: not implemented yet")
	return nil
}

// HandleEditYear — шаг редактирования года (заглушка).
func (h *CarHandler) HandleEditYear(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	h.logger.Info("HandleEditYear: not implemented yet")
	return nil
}

// HandleEditMileage — шаг редактирования пробега (заглушка).
func (h *CarHandler) HandleEditMileage(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	h.logger.Info("HandleEditMileage: not implemented yet")
	return nil
}

// HandleShowCar — открыть карточку авто.
func (h *CarHandler) HandleShowCar(ctx context.Context, event *dto.MessageEventObject) error {
	user, err := h.userService.FindUser(ctx, event.UserID)
	if err != nil {
		return fmt.Errorf("[HandleShowCar] find user: %w", err)
	}

	car, err := h.carService.FindCar(ctx, user.ID)
	if err != nil {
		return h.userService.SendMessage(ctx, event.UserID, event.PeerID,
			"Автомобиль не найден. Напишите /start.", nil)
	}

	return h.carService.SendCar(ctx, event.UserID, event.PeerID, car)
}

// HandleSaveCar - Сохраняем авто для пользователя
func (h *CarHandler) HandleSaveCar(ctx context.Context, event *dto.MessageEventObject) error {
	if _, err := h.carService.SaveCar(ctx, event.UserID); err != nil {
		return fmt.Errorf("[HandleSaveCar]: failed to save car: %w", err)
	}

	return h.homeService.SendHome(ctx, event.UserID, event.PeerID)
}
