package services

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"ecommerce/internal/config"
	"ecommerce/internal/vk/domain"
	"ecommerce/internal/vk/enums"
	"ecommerce/internal/vk/repositories"
	"ecommerce/pkg/database"
	"ecommerce/pkg/pdf"
	"ecommerce/pkg/storage"
	"ecommerce/pkg/vk/dto"
	"ecommerce/pkg/vk/helpers"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/google/uuid"
)

type ActService struct {
	*BaseService
	actRepository         *repositories.ActRepository
	appointmentRepository *repositories.AppointmentRepository
	userRepository        *repositories.UserRepository
	carRepository         *repositories.CarRepository
	reminderRepository    *repositories.ReminderRepository
	store                 storage.ObjectStorage
	serviceCfg            config.ServiceConfig
}

func NewActService(
	baseService *BaseService,
	actRepository *repositories.ActRepository,
	appointmentRepository *repositories.AppointmentRepository,
	userRepository *repositories.UserRepository,
	carRepository *repositories.CarRepository,
	reminderRepository *repositories.ReminderRepository,
	store storage.ObjectStorage,
	serviceCfg config.ServiceConfig,
) *ActService {
	return &ActService{
		BaseService:           baseService,
		actRepository:         actRepository,
		appointmentRepository: appointmentRepository,
		userRepository:        userRepository,
		reminderRepository:    reminderRepository,
		carRepository:         carRepository,
		store:                 store,
		serviceCfg:            serviceCfg,
	}
}

// ListForUser — акты клиента.
func (s *ActService) ListForUser(ctx context.Context, vkUserID int) ([]domain.ActListItem, error) {
	user, err := s.userRepository.FindByVkID(ctx, s.userRepository.Pool(), vkUserID)
	if err != nil {
		return nil, err
	}
	return s.actRepository.ListByUserID(ctx, s.actRepository.Pool(), user.ID, 20)
}

// BuildActsKeyboard — кнопки скачивания PDF.
func (s *ActService) BuildActsKeyboard(acts []domain.ActListItem) *dto.Keyboard {
	kb := &dto.Keyboard{Inline: true}
	for _, a := range acts {
		label := "📄 " + a.ActNumber
		kb.Buttons = append(kb.Buttons, []dto.Button{
			{
				Action: dto.Action{
					Type:  "callback",
					Label: label,
					Payload: helpers.MakePayload(map[string]string{
						"action": enums.DownloadActPDF.String(),
						"id":     a.ID.String(),
					}),
				},
			},
		})
	}
	return kb
}

// SendActPDFToUser отдаёт PDF: пробует doc в ВК, иначе подписанную ссылку (без scope docs).
func (s *ActService) SendActPDFToUser(ctx context.Context, vkUserID int, actID uuid.UUID) error {
	act, err := s.actRepository.FindByID(ctx, s.actRepository.Pool(), actID)
	if err != nil {
		return err
	}
	if act == nil || act.PDFKey == "" {
		return fmt.Errorf("act pdf not found")
	}

	link, linkErr := s.SignedDownloadURL(act.ID, 24*time.Hour)

	rc, err := s.store.Get(ctx, act.PDFKey)
	if err == nil {
		data, readErr := io.ReadAll(rc)
		_ = rc.Close()
		if readErr == nil && len(data) > 0 {
			filename := fmt.Sprintf("act-%s.pdf", sanitizeFilename(act.ActNumber))
			attachment, upErr := s.client.UploadMessageDoc(ctx, vkUserID, filename, data)
			if upErr == nil {
				return s.SendMessageWithAttachment(ctx, vkUserID, vkUserID,
					fmt.Sprintf("Акт №%s", act.ActNumber), attachment, nil)
			}
			s.logger.Error("UploadMessageDoc fallback to link: " + upErr.Error())
		}
	} else {
		s.logger.Error("S3 Get pdf: " + err.Error())
	}

	if linkErr != nil {
		return fmt.Errorf("pdf delivery: %w", linkErr)
	}
	return s.SendMessage(ctx, vkUserID, vkUserID,
		fmt.Sprintf("Акт №%s — скачайте PDF по ссылке (действует 24 часа):\n%s", act.ActNumber, link), nil)
}

// SignedDownloadURL — публичная ссылка на PDF с HMAC.
func (s *ActService) SignedDownloadURL(actID uuid.UUID, ttl time.Duration) (string, error) {
	if s.serviceCfg.PublicBaseURL == "" {
		return "", fmt.Errorf("PUBLIC_BASE_URL is not set")
	}
	if s.serviceCfg.DownloadSecret == "" {
		return "", fmt.Errorf("download secret is empty")
	}
	exp := time.Now().Add(ttl).Unix()
	sig := s.signActDownload(actID.String(), exp)
	return fmt.Sprintf("%s/vk/acts/pdf?id=%s&exp=%d&sig=%s",
		s.serviceCfg.PublicBaseURL, actID.String(), exp, sig), nil
}

// ReadPDFIfValid — проверка подписи и чтение PDF из S3.
func (s *ActService) ReadPDFIfValid(ctx context.Context, actID uuid.UUID, exp int64, sig string) ([]byte, string, error) {
	if s.serviceCfg.DownloadSecret == "" {
		return nil, "", fmt.Errorf("download secret is empty")
	}
	if time.Now().Unix() > exp {
		return nil, "", fmt.Errorf("link expired")
	}
	want := s.signActDownload(actID.String(), exp)
	if !hmac.Equal([]byte(want), []byte(sig)) {
		return nil, "", fmt.Errorf("invalid signature")
	}

	act, err := s.actRepository.FindByID(ctx, s.actRepository.Pool(), actID)
	if err != nil {
		return nil, "", err
	}
	if act == nil || act.PDFKey == "" {
		return nil, "", fmt.Errorf("act pdf not found")
	}

	rc, err := s.store.Get(ctx, act.PDFKey)
	if err != nil {
		return nil, "", err
	}
	defer rc.Close()
	data, err := io.ReadAll(rc)
	if err != nil {
		return nil, "", err
	}
	name := fmt.Sprintf("act-%s.pdf", sanitizeFilename(act.ActNumber))
	return data, name, nil
}

func (s *ActService) signActDownload(actID string, exp int64) string {
	mac := hmac.New(sha256.New, []byte(s.serviceCfg.DownloadSecret))
	_, _ = mac.Write([]byte(actID))
	_, _ = mac.Write([]byte("|"))
	_, _ = mac.Write([]byte(strconv.FormatInt(exp, 10)))
	return hex.EncodeToString(mac.Sum(nil))
}

func sanitizeFilename(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			out = append(out, r)
		default:
			out = append(out, '_')
		}
	}
	if len(out) == 0 {
		return "act"
	}
	return string(out)
}

// CompleteAppointment создаёт акт, PDF, кладёт в S3, завершает запись, шлёт клиенту.
func (s *ActService) CompleteAppointment(
	ctx context.Context,
	appointmentID uuid.UUID,
	works, parts []domain.DraftItem,
	receiptJPEG []byte,
) (*domain.Act, error) {
	appt, err := s.appointmentRepository.FindByID(ctx, s.appointmentRepository.Pool(), appointmentID)
	if err != nil {
		return nil, err
	}
	if appt == nil {
		return nil, fmt.Errorf("appointment not found")
	}
	if appt.Status != domain.AppointmentStatusConfirmed && appt.Status != domain.AppointmentStatusPending {
		return nil, fmt.Errorf("appointment status %s cannot be completed", appt.Status)
	}

	car, err := s.carRepository.FindByID(ctx, s.carRepository.Pool(), appt.CarID)
	if err != nil || car == nil {
		return nil, fmt.Errorf("car not found")
	}
	client, err := s.userRepository.FindByID(ctx, s.userRepository.Pool(), appt.UserID)
	if err != nil || client == nil {
		return nil, fmt.Errorf("client not found")
	}

	items := append(append([]domain.DraftItem{}, works...), parts...)
	if len(items) == 0 {
		return nil, fmt.Errorf("no work items")
	}
	total := domain.SumDraftItems(items)
	now := time.Now()

	var act domain.Act
	err = s.actRepository.WithTx(ctx, func(q database.Querier) error {
		number, err := s.actRepository.NextActNumber(ctx, q, now.Year())
		if err != nil {
			return err
		}
		apptID := appointmentID
		act = domain.Act{
			CarID:          car.ID,
			AppointmentID:  &apptID,
			ActNumber:      number,
			ServiceDate:    now,
			ServiceName:    s.serviceCfg.Name,
			ServiceCity:    s.serviceCfg.City,
			TotalAmount:    total,
			WarrantyMonths: 6,
		}
		if err := s.actRepository.Create(ctx, q, &act); err != nil {
			return err
		}

		act.Items = nil
		for _, d := range items {
			qty := d.Quantity
			if qty < 1 {
				qty = 1
			}
			item := &domain.ActItem{
				ActID:    act.ID,
				ItemType: d.ItemType,
				Name:     d.Name,
				Price:    d.Price,
				Quantity: qty,
			}
			if err := s.actRepository.CreateItem(ctx, q, item); err != nil {
				return err
			}
			act.Items = append(act.Items, *item)
		}

		desc := formatActDescription(items)
		mileage := car.Mileage
		if err := s.actRepository.CreateServiceRecord(ctx, q, car.ID, act.ID, now, desc, &mileage); err != nil {
			return err
		}

		if s.reminderRepository != nil {
			if err := s.reminderRepository.ScheduleNextTO(ctx, q, car.ID, now); err != nil {
				return fmt.Errorf("schedule TO reminder: %w", err)
			}
		}

		return s.appointmentRepository.UpdateStatus(ctx, q, appointmentID, domain.AppointmentStatusCompleted)
	})
	if err != nil {
		return nil, fmt.Errorf("[CompleteAppointment]: %w", err)
	}

	if len(receiptJPEG) > 0 {
		key := storage.ReceiptKey(act.ID.String())
		if err := s.store.Put(ctx, key, bytes.NewReader(receiptJPEG), int64(len(receiptJPEG)), "image/jpeg"); err != nil {
			s.logger.Error("receipt put: " + err.Error())
		} else {
			act.ReceiptKey = key
			_ = s.actRepository.UpdateReceiptKey(ctx, s.actRepository.Pool(), act.ID, key)
		}
	}

	var receiptBytes []byte
	if act.ReceiptKey != "" {
		if rc, err := s.store.Get(ctx, act.ReceiptKey); err == nil {
			receiptBytes, _ = io.ReadAll(rc)
			_ = rc.Close()
		}
	}

	pdfBytes, err := pdf.GenerateActPDF(pdf.ActDocument{
		Act:          act,
		CarBrand:     car.Brand,
		CarModel:     car.Model,
		LicensePlate: car.LicensePlate,
		ReceiptJPEG:  receiptBytes,
	})
	if err != nil {
		return nil, fmt.Errorf("generate pdf: %w", err)
	}

	pdfKey := storage.ActPDFKey(act.ID.String())
	if err := s.store.Put(ctx, pdfKey, bytes.NewReader(pdfBytes), int64(len(pdfBytes)), "application/pdf"); err != nil {
		return nil, fmt.Errorf("put pdf: %w", err)
	}
	act.PDFKey = pdfKey
	_ = s.actRepository.UpdatePDFKey(ctx, s.actRepository.Pool(), act.ID, pdfKey)

	attachment, err := s.client.UploadMessageDoc(ctx, client.VkID,
		fmt.Sprintf("act-%s.pdf", sanitizeFilename(act.ActNumber)), pdfBytes)
	if err != nil {
		s.logger.Error("notify client pdf: " + err.Error())
		_ = s.SendMessage(ctx, client.VkID, client.VkID,
			fmt.Sprintf("Работы завершены. Акт №%s на сумму %.0f ₽ готов — скачайте в разделе «Акты».",
				act.ActNumber, act.TotalAmount), nil)
	} else {
		_ = s.SendMessageWithAttachment(ctx, client.VkID, client.VkID,
			fmt.Sprintf("Работы завершены. Акт №%s на сумму %.0f ₽.", act.ActNumber, act.TotalAmount),
			attachment, nil)
	}

	return &act, nil
}

// EncodeDraftItems / DecodeDraftItems — temp_data JSON.
func EncodeDraftItems(items []domain.DraftItem) string {
	b, _ := json.Marshal(items)
	return string(b)
}

func DecodeDraftItems(raw string) []domain.DraftItem {
	if raw == "" {
		return nil
	}
	var items []domain.DraftItem
	_ = json.Unmarshal([]byte(raw), &items)
	return items
}

func formatActDescription(items []domain.DraftItem) string {
	var parts []string
	for _, it := range items {
		parts = append(parts, it.Name)
	}
	if len(parts) == 0 {
		return "Обслуживание"
	}
	out := parts[0]
	for i := 1; i < len(parts); i++ {
		out += ", " + parts[i]
	}
	return out
}
