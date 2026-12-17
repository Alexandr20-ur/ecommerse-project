package services

import (
	"context"
	"ecommerce/internal/vk/domain"
	"ecommerce/internal/vk/enums"
	"ecommerce/internal/vk/repositories"
	"ecommerce/pkg/vk/dto"
	"ecommerce/pkg/vk/helpers"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

type HomeService struct {
	*BaseService
	userRepository        *repositories.UserRepository
	carRepository         *repositories.CarRepository
	appointmentRepository *repositories.AppointmentRepository
	adminService          *AdminService
}

func NewHomeService(
	baseService *BaseService,
	userRepository *repositories.UserRepository,
	carRepository *repositories.CarRepository,
	appointmentRepository *repositories.AppointmentRepository,
	adminService *AdminService,
) *HomeService {
	return &HomeService{
		BaseService:           baseService,
		userRepository:        userRepository,
		carRepository:         carRepository,
		appointmentRepository: appointmentRepository,
		adminService:          adminService,
	}
}

// BuildHomeView собирает данные главной: авто + ближайшая запись.
func (s *HomeService) BuildHomeView(ctx context.Context, vkUserID int) (*domain.HomeView, error) {
	user, err := s.userRepository.FindByVkID(ctx, s.userRepository.Pool(), vkUserID)
	if err != nil {
		return nil, fmt.Errorf("[BuildHomeView] find user: %w", err)
	}

	view := &domain.HomeView{FirstName: user.FirstName}

	car, err := s.carRepository.FindByUserID(ctx, s.carRepository.Pool(), user.ID)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("[BuildHomeView] find car: %w", err)
		}
	} else {
		view.Car = car
	}

	if view.Car != nil {
		appt, err := s.appointmentRepository.FindUpcomingActive(
			ctx,
			s.appointmentRepository.Pool(),
			user.ID,
			time.Now(),
		)
		if err != nil {
			return nil, fmt.Errorf("[BuildHomeView] find appointment: %w", err)
		}
		view.Appointment = appt
	}

	return view, nil
}

// SendHome отправляет экран «Главная» (клиент) или панель админа.
func (s *HomeService) SendHome(ctx context.Context, vkUserID, peerID int) error {
	user, err := s.userRepository.FindByVkID(ctx, s.userRepository.Pool(), vkUserID)
	if err != nil {
		return fmt.Errorf("[SendHome] find user: %w", err)
	}

	if user.IsAdmin() {
		return s.SendMessage(ctx, vkUserID, peerID,
			"Панель администратора АвтоМастер.\nВыберите раздел:",
			s.adminService.BuildAdminKeyboard())
	}

	view, err := s.BuildHomeView(ctx, vkUserID)
	if err != nil {
		return err
	}

	if !view.HasCar() {
		return s.SendWelcome(ctx, vkUserID, peerID)
	}

	return s.SendTemplate(ctx, vkUserID, peerID, "home.tmpl", view, s.BuildHomeKeyboard())
}

// BuildHomeKeyboard — меню главной.
func (s *HomeService) BuildHomeKeyboard() *dto.Keyboard {
	return &dto.Keyboard{
		Inline: true,
		Buttons: [][]dto.Button{
			{
				{
					Action: dto.Action{
						Type:    "callback",
						Label:   "🚗 Моё авто",
						Payload: helpers.MakePayload(map[string]string{"action": enums.ShowCar.String()}),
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
						Label:   "Запись на ТО",
						Payload: helpers.MakePayload(map[string]string{"action": enums.SignUp.String()}),
					},
				},
			},
		},
	}
}
