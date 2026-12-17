package handlers

import (
	"context"
	"ecommerce/internal/vk/domain"
	"ecommerce/internal/vk/enums"
	"ecommerce/internal/vk/services"
	"ecommerce/pkg/pdf"
	"ecommerce/pkg/vk/dto"
	"fmt"

	"github.com/google/uuid"
)

// ActCompleter — завершение записи и создание акта.
type ActCompleter interface {
	CompleteAppointment(
		ctx context.Context,
		appointmentID uuid.UUID,
		works, parts []domain.DraftItem,
		receiptJPEG []byte,
	) (*domain.Act, error)
}

// HandleComplete — старт оформления акта по записи.
func (h *AdminHandler) HandleComplete(ctx context.Context, event *dto.MessageEventObject) error {
	id, err := parseAppointmentID(event.Payload.ID)
	if err != nil {
		return h.userService.SendMessage(ctx, event.UserID, event.PeerID, "Некорректная запись.", nil)
	}

	view, err := h.adminService.GetBooking(ctx, id)
	if err != nil {
		return err
	}
	if view == nil {
		return h.userService.SendMessage(ctx, event.UserID, event.PeerID, "Запись не найдена.", nil)
	}
	if view.Status != domain.AppointmentStatusConfirmed && view.Status != domain.AppointmentStatusPending {
		return h.userService.SendMessage(ctx, event.UserID, event.PeerID,
			"Завершить можно только активную запись (ожидает/подтверждена).", nil)
	}

	admin, err := h.userService.FindUser(ctx, event.UserID)
	if err != nil {
		return err
	}

	admin.TempData.Set(domain.TempAdminActAppointmentID, id.String())
	admin.TempData.Set(domain.TempAdminActWorksJSON, "[]")
	admin.TempData.Set(domain.TempAdminActPartsJSON, "[]")
	if err := h.userService.UpdateTmpData(ctx, admin.VkID, admin.TempData); err != nil {
		return err
	}
	if err := h.userService.UpdateState(ctx, admin.VkID, enums.AdminActWork); err != nil {
		return err
	}

	return h.userService.SendMessage(ctx, event.UserID, event.PeerID,
		"Введите работы — по одной в строке (можно сразу несколько):\nНазвание | цена\n\nПример:\nЗамена колодок | 3200\nДиагностика ходовой | 1500\n\nКогда закончите — нажмите «Готово».",
		h.adminService.BuildActWorksKeyboard())
}

// HandleActWorkLine — одна или несколько строк работ.
func (h *AdminHandler) HandleActWorkLine(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	items, err := pdf.ParseWorkLines(msg.Text)
	if err != nil {
		return h.userService.SendMessage(ctx, msg.FromID, msg.PeerID,
			"Не понял. Формат (каждая работа с новой строки):\nНазвание | цена",
			h.adminService.BuildActWorksKeyboard())
	}

	works := services.DecodeDraftItems(user.TempData.Get(domain.TempAdminActWorksJSON))
	works = append(works, items...)
	user.TempData.Set(domain.TempAdminActWorksJSON, services.EncodeDraftItems(works))
	if err := h.userService.UpdateTmpData(ctx, user.VkID, user.TempData); err != nil {
		return err
	}

	return h.userService.SendMessage(ctx, msg.FromID, msg.PeerID,
		fmt.Sprintf("Добавлено работ: %d (всего %d). Ещё или «Готово».", len(items), len(works)),
		h.adminService.BuildActWorksKeyboard())
}

// HandleActDoneWorks — переход к запчастям.
func (h *AdminHandler) HandleActDoneWorks(ctx context.Context, event *dto.MessageEventObject) error {
	user, err := h.userService.FindUser(ctx, event.UserID)
	if err != nil {
		return err
	}
	works := services.DecodeDraftItems(user.TempData.Get(domain.TempAdminActWorksJSON))
	if len(works) == 0 {
		return h.userService.SendMessage(ctx, event.UserID, event.PeerID,
			"Добавьте хотя бы одну работу.", h.adminService.BuildActWorksKeyboard())
	}

	if err := h.userService.UpdateState(ctx, user.VkID, enums.AdminActPart); err != nil {
		return err
	}
	return h.userService.SendMessage(ctx, event.UserID, event.PeerID,
		"Запчасти — по одной в строке (можно сразу несколько):\nНазвание | цена | кол-во\n\nПример:\nКолодки | 4700 | 1\nФильтр | 800 | 2",
		h.adminService.BuildActPartsKeyboard())
}

// HandleActPartLine — одна или несколько строк запчастей.
func (h *AdminHandler) HandleActPartLine(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	items, err := pdf.ParsePartLines(msg.Text)
	if err != nil {
		return h.userService.SendMessage(ctx, msg.FromID, msg.PeerID,
			"Не понял. Формат (каждая запчасть с новой строки):\nНазвание | цена | кол-во",
			h.adminService.BuildActPartsKeyboard())
	}

	parts := services.DecodeDraftItems(user.TempData.Get(domain.TempAdminActPartsJSON))
	parts = append(parts, items...)
	user.TempData.Set(domain.TempAdminActPartsJSON, services.EncodeDraftItems(parts))
	if err := h.userService.UpdateTmpData(ctx, user.VkID, user.TempData); err != nil {
		return err
	}

	return h.userService.SendMessage(ctx, msg.FromID, msg.PeerID,
		fmt.Sprintf("Добавлено запчастей: %d (всего %d). Ещё или «Готово».", len(items), len(parts)),
		h.adminService.BuildActPartsKeyboard())
}

// HandleActDoneParts / HandleActSkipParts — к фото чека.
func (h *AdminHandler) HandleActDoneParts(ctx context.Context, event *dto.MessageEventObject) error {
	return h.goToReceipt(ctx, event.UserID, event.PeerID)
}

func (h *AdminHandler) HandleActSkipParts(ctx context.Context, event *dto.MessageEventObject) error {
	user, err := h.userService.FindUser(ctx, event.UserID)
	if err != nil {
		return err
	}
	user.TempData.Set(domain.TempAdminActPartsJSON, "[]")
	_ = h.userService.UpdateTmpData(ctx, user.VkID, user.TempData)
	return h.goToReceipt(ctx, event.UserID, event.PeerID)
}

func (h *AdminHandler) goToReceipt(ctx context.Context, userID, peerID int) error {
	if err := h.userService.UpdateState(ctx, userID, enums.AdminActReceipt); err != nil {
		return err
	}
	return h.userService.SendMessage(ctx, userID, peerID,
		"Пришлите фото чека или нажмите «Пропустить чек».",
		h.adminService.BuildActReceiptKeyboard())
}

// HandleActReceiptPhoto — фото чека → финализация.
func (h *AdminHandler) HandleActReceiptPhoto(ctx context.Context, msg *dto.MessageDetails, user *domain.User) error {
	var jpeg []byte
	for _, att := range msg.Attachments {
		if att.Type == "photo" && att.Photo != nil {
			url := att.Photo.LargestURL()
			if url == "" {
				continue
			}
			data, err := h.downloadURL(ctx, url)
			if err != nil {
				return h.userService.SendMessage(ctx, msg.FromID, msg.PeerID,
					"Не удалось скачать фото. Попробуйте ещё раз или пропустите.",
					h.adminService.BuildActReceiptKeyboard())
			}
			jpeg = data
			break
		}
	}
	if jpeg == nil && msg.Text != "" {
		return h.userService.SendMessage(ctx, msg.FromID, msg.PeerID,
			"Нужно фото чека или кнопка «Пропустить чек».",
			h.adminService.BuildActReceiptKeyboard())
	}
	return h.finalizeAct(ctx, msg.FromID, msg.PeerID, user, jpeg)
}

// HandleActSkipReceipt — без чека.
func (h *AdminHandler) HandleActSkipReceipt(ctx context.Context, event *dto.MessageEventObject) error {
	user, err := h.userService.FindUser(ctx, event.UserID)
	if err != nil {
		return err
	}
	return h.finalizeAct(ctx, event.UserID, event.PeerID, user, nil)
}

func (h *AdminHandler) finalizeAct(ctx context.Context, userID, peerID int, user *domain.User, receipt []byte) error {
	if h.actService == nil {
		return fmt.Errorf("act service not configured")
	}

	rawID := user.TempData.Get(domain.TempAdminActAppointmentID)
	apptID, err := uuid.Parse(rawID)
	if err != nil {
		return h.userService.SendMessage(ctx, userID, peerID, "Сессия акта устарела. Откройте запись снова.", nil)
	}

	works := services.DecodeDraftItems(user.TempData.Get(domain.TempAdminActWorksJSON))
	parts := services.DecodeDraftItems(user.TempData.Get(domain.TempAdminActPartsJSON))

	act, err := h.actService.CompleteAppointment(ctx, apptID, works, parts, receipt)
	if err != nil {
		return fmt.Errorf("[finalizeAct]: %w", err)
	}

	user.TempData.Set(domain.TempAdminActAppointmentID, "")
	user.TempData.Set(domain.TempAdminActWorksJSON, "")
	user.TempData.Set(domain.TempAdminActPartsJSON, "")
	_ = h.userService.UpdateTmpData(ctx, user.VkID, user.TempData)
	_ = h.userService.UpdateState(ctx, user.VkID, enums.Idle)

	return h.userService.SendMessage(ctx, userID, peerID,
		fmt.Sprintf("Акт №%s создан на сумму %.0f ₽. Клиенту отправлен PDF.", act.ActNumber, act.TotalAmount),
		h.adminService.BuildAdminKeyboard())
}

func (h *AdminHandler) downloadURL(ctx context.Context, url string) ([]byte, error) {
	if h.downloader == nil {
		return nil, fmt.Errorf("downloader not set")
	}
	return h.downloader.DownloadURL(ctx, url)
}
