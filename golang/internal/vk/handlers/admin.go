package handlers

import (
	"context"
	"ecommerce/internal/vk/domain"
	"ecommerce/internal/vk/enums"
	"ecommerce/pkg/log"
	"ecommerce/pkg/vk/dto"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// AdminUserService — пользователь для админ-сценариев.
type AdminUserService interface {
	FindUser(ctx context.Context, userID int) (*domain.User, error)
	UpdateState(ctx context.Context, vkUserID int, state enums.State) error
	UpdateTmpData(ctx context.Context, vkUserID int, data domain.TempData) error
	SendMessage(ctx context.Context, userID, peerID int, text string, keyboard *dto.Keyboard) error
}

// AdminBookingsService — операции админа над записями.
type AdminBookingsService interface {
	ListToday(ctx context.Context) ([]domain.AdminBookingView, error)
	ListUpcoming(ctx context.Context) ([]domain.AdminBookingView, error)
	GetBooking(ctx context.Context, id uuid.UUID) (*domain.AdminBookingView, error)
	ConfirmBooking(ctx context.Context, id uuid.UUID) (*domain.AdminBookingView, error)
	CancelBooking(ctx context.Context, id uuid.UUID) (*domain.AdminBookingView, error)
	FreeSlotsToday(ctx context.Context) ([]domain.Slot, error)
	BuildAdminKeyboard() *dto.Keyboard
	BuildBookingActionsKeyboard(appointmentID uuid.UUID, status string) *dto.Keyboard
	BuildBookingsListKeyboard(bookings []domain.AdminBookingView) *dto.Keyboard
	BuildActWorksKeyboard() *dto.Keyboard
	BuildActPartsKeyboard() *dto.Keyboard
	BuildActReceiptKeyboard() *dto.Keyboard
}

// URLDownloader — скачивание фото чека.
type URLDownloader interface {
	DownloadURL(ctx context.Context, fileURL string) ([]byte, error)
}

type AdminHandler struct {
	logger       *log.Logger
	userService  AdminUserService
	adminService AdminBookingsService
	actService   ActCompleter
	downloader   URLDownloader
}

func NewAdminHandler(
	logger *log.Logger,
	userService AdminUserService,
	adminService AdminBookingsService,
	actService ActCompleter,
	downloader URLDownloader,
) *AdminHandler {
	return &AdminHandler{
		logger:       logger,
		userService:  userService,
		adminService: adminService,
		actService:   actService,
		downloader:   downloader,
	}
}

// HandleBookingsToday — записи на сегодня.
func (h *AdminHandler) HandleBookingsToday(ctx context.Context, event *dto.MessageEventObject) error {
	bookings, err := h.adminService.ListToday(ctx)
	if err != nil {
		return fmt.Errorf("[HandleBookingsToday]: %w", err)
	}
	return h.sendBookingsList(ctx, event, "Записи на сегодня:", bookings)
}

// HandleBookingsUpcoming — ближайшие записи.
func (h *AdminHandler) HandleBookingsUpcoming(ctx context.Context, event *dto.MessageEventObject) error {
	bookings, err := h.adminService.ListUpcoming(ctx)
	if err != nil {
		return fmt.Errorf("[HandleBookingsUpcoming]: %w", err)
	}
	return h.sendBookingsList(ctx, event, "Ближайшие записи:", bookings)
}

// HandleFreeSlots — свободные окна.
func (h *AdminHandler) HandleFreeSlots(ctx context.Context, event *dto.MessageEventObject) error {
	slots, err := h.adminService.FreeSlotsToday(ctx)
	if err != nil {
		return fmt.Errorf("[HandleFreeSlots]: %w", err)
	}
	if len(slots) == 0 {
		return h.userService.SendMessage(ctx, event.UserID, event.PeerID,
			"Свободных окон нет.", h.adminService.BuildAdminKeyboard())
	}

	var b strings.Builder
	b.WriteString("Свободные окна:\n")
	for _, slot := range slots {
		b.WriteString("• ")
		b.WriteString(slot.DisplayString())
		b.WriteByte('\n')
	}
	return h.userService.SendMessage(ctx, event.UserID, event.PeerID, b.String(), h.adminService.BuildAdminKeyboard())
}

// HandleOpenBooking — карточка записи.
func (h *AdminHandler) HandleOpenBooking(ctx context.Context, event *dto.MessageEventObject) error {
	id, err := parseAppointmentID(event.Payload.ID)
	if err != nil {
		return h.userService.SendMessage(ctx, event.UserID, event.PeerID, "Некорректная запись.", nil)
	}

	view, err := h.adminService.GetBooking(ctx, id)
	if err != nil {
		return fmt.Errorf("[HandleOpenBooking]: %w", err)
	}
	if view == nil {
		return h.userService.SendMessage(ctx, event.UserID, event.PeerID, "Запись не найдена.", nil)
	}

	return h.userService.SendMessage(ctx, event.UserID, event.PeerID,
		view.FormatCard(), h.adminService.BuildBookingActionsKeyboard(view.AppointmentID, view.Status))
}

// HandleConfirm — подтвердить запись.
func (h *AdminHandler) HandleConfirm(ctx context.Context, event *dto.MessageEventObject) error {
	id, err := parseAppointmentID(event.Payload.ID)
	if err != nil {
		return h.userService.SendMessage(ctx, event.UserID, event.PeerID, "Некорректная запись.", nil)
	}

	current, err := h.adminService.GetBooking(ctx, id)
	if err != nil {
		return fmt.Errorf("[HandleConfirm] get: %w", err)
	}
	if current == nil {
		return h.userService.SendMessage(ctx, event.UserID, event.PeerID, "Запись не найдена.", nil)
	}
	if current.Status != domain.AppointmentStatusPending {
		return h.userService.SendMessage(ctx, event.UserID, event.PeerID,
			"Запись уже не ожидает подтверждения.\n\n"+current.FormatCard(),
			h.adminService.BuildBookingActionsKeyboard(current.AppointmentID, current.Status))
	}

	view, err := h.adminService.ConfirmBooking(ctx, id)
	if err != nil {
		return fmt.Errorf("[HandleConfirm]: %w", err)
	}
	if view == nil {
		return h.userService.SendMessage(ctx, event.UserID, event.PeerID, "Запись не найдена.", nil)
	}

	_ = h.userService.SendMessage(ctx, view.ClientVkID, view.ClientVkID,
		"Ваша запись подтверждена: "+view.SlotDisplay, nil)

	return h.userService.SendMessage(ctx, event.UserID, event.PeerID,
		"Подтверждено.\n\n"+view.FormatCard(),
		h.adminService.BuildBookingActionsKeyboard(view.AppointmentID, view.Status))
}

// HandleCancel — отменить запись.
func (h *AdminHandler) HandleCancel(ctx context.Context, event *dto.MessageEventObject) error {
	id, err := parseAppointmentID(event.Payload.ID)
	if err != nil {
		return h.userService.SendMessage(ctx, event.UserID, event.PeerID, "Некорректная запись.", nil)
	}

	view, err := h.adminService.CancelBooking(ctx, id)
	if err != nil {
		return fmt.Errorf("[HandleCancel]: %w", err)
	}
	if view == nil {
		return h.userService.SendMessage(ctx, event.UserID, event.PeerID, "Запись не найдена.", nil)
	}

	_ = h.userService.SendMessage(ctx, view.ClientVkID, view.ClientVkID,
		"Ваша запись отменена: "+view.SlotDisplay+". Можете выбрать другое окно.", nil)

	return h.userService.SendMessage(ctx, event.UserID, event.PeerID,
		"Отменено.\n\n"+view.FormatCard(), h.adminService.BuildAdminKeyboard())
}

// HandleMessage — старт диалога с клиентом.
func (h *AdminHandler) HandleMessage(ctx context.Context, event *dto.MessageEventObject) error {
	id, err := parseAppointmentID(event.Payload.ID)
	if err != nil {
		return h.userService.SendMessage(ctx, event.UserID, event.PeerID, "Некорректная запись.", nil)
	}

	view, err := h.adminService.GetBooking(ctx, id)
	if err != nil {
		return fmt.Errorf("[HandleMessage]: %w", err)
	}
	if view == nil {
		return h.userService.SendMessage(ctx, event.UserID, event.PeerID, "Запись не найдена.", nil)
	}

	admin, err := h.userService.FindUser(ctx, event.UserID)
	if err != nil {
		return fmt.Errorf("[HandleMessage] find admin: %w", err)
	}

	admin.TempData.Set(domain.TempAdminMessageVkID, strconv.Itoa(view.ClientVkID))
	if err := h.userService.UpdateTmpData(ctx, admin.VkID, admin.TempData); err != nil {
		return fmt.Errorf("[HandleMessage] temp: %w", err)
	}
	if err := h.userService.UpdateState(ctx, admin.VkID, enums.AdminMessageUser); err != nil {
		return fmt.Errorf("[HandleMessage] state: %w", err)
	}

	return h.userService.SendMessage(ctx, event.UserID, event.PeerID,
		fmt.Sprintf("Напишите сообщение для %s:", view.ClientName), nil)
}

// HandleAdminMessageUser — отправка текста клиенту.
func (h *AdminHandler) HandleAdminMessageUser(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	rawVkID := user.TempData.Get(domain.TempAdminMessageVkID)
	clientVkID, err := strconv.Atoi(rawVkID)
	if err != nil || clientVkID == 0 {
		_ = h.userService.UpdateState(ctx, user.VkID, enums.Idle)
		return h.userService.SendMessage(ctx, msg.FromID, msg.PeerID,
			"Не удалось определить клиента. Откройте запись снова.", h.adminService.BuildAdminKeyboard())
	}

	text := strings.TrimSpace(msg.Text)
	if text == "" {
		return h.userService.SendMessage(ctx, msg.FromID, msg.PeerID,
			"Введите текст сообщения клиенту:", nil)
	}

	if err := h.userService.SendMessage(ctx, clientVkID, clientVkID,
		"Сообщение от автосервиса:\n"+text, nil); err != nil {
		return fmt.Errorf("[HandleAdminMessageUser] send to client: %w", err)
	}

	user.TempData.Set(domain.TempAdminMessageVkID, "")
	_ = h.userService.UpdateTmpData(ctx, user.VkID, user.TempData)
	_ = h.userService.UpdateState(ctx, user.VkID, enums.Idle)

	return h.userService.SendMessage(ctx, msg.FromID, msg.PeerID,
		"Сообщение отправлено.", h.adminService.BuildAdminKeyboard())
}

func (h *AdminHandler) sendBookingsList(
	ctx context.Context,
	event *dto.MessageEventObject,
	title string,
	bookings []domain.AdminBookingView,
) error {
	if len(bookings) == 0 {
		return h.userService.SendMessage(ctx, event.UserID, event.PeerID,
			title+"\nПока пусто.", h.adminService.BuildAdminKeyboard())
	}

	var b strings.Builder
	b.WriteString(title)
	b.WriteByte('\n')
	for _, item := range bookings {
		b.WriteString("\n• ")
		b.WriteString(item.SlotDisplay)
		b.WriteString(" — ")
		b.WriteString(item.CarLabel())
		b.WriteString("\n  ")
		b.WriteString(item.ClientName)
		b.WriteString(" · ")
		b.WriteString(item.WorkLabel())
		b.WriteString(" (")
		b.WriteString(item.StatusLabel())
		b.WriteByte(')')
	}
	b.WriteString("\n\nВыберите запись:")

	return h.userService.SendMessage(ctx, event.UserID, event.PeerID,
		b.String(), h.adminService.BuildBookingsListKeyboard(bookings))
}

func parseAppointmentID(raw string) (uuid.UUID, error) {
	if raw == "" {
		return uuid.Nil, fmt.Errorf("empty id")
	}
	return uuid.Parse(raw)
}
