package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	AppointmentStatusPending   = "pending"
	AppointmentStatusConfirmed = "confirmed"
	AppointmentStatusCanceled  = "canceled"
	AppointmentStatusCompleted = "completed"

	WorkTypeOil        = "oil"
	WorkTypeInspection = "inspection"
	WorkTypeCustom     = "custom"
)

// Appointment — запись клиента на ТО.
type Appointment struct {
	ID          uuid.UUID `json:"id"`
	SlotID      uuid.UUID `json:"slot_id"`
	CarID       uuid.UUID `json:"car_id"`
	UserID      uuid.UUID `json:"user_id"`
	Status      string    `json:"status"`
	WorkType    string    `json:"work_type"`
	WorkRequest string    `json:"work_request"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// WorkTypeLabel — текст работ для сообщений.
func WorkTypeLabel(workType, workRequest string) string {
	switch workType {
	case WorkTypeOil:
		return "Замена масла"
	case WorkTypeInspection:
		return "Первичный осмотр"
	case WorkTypeCustom:
		if workRequest != "" {
			return workRequest
		}
		return "Свой запрос"
	default:
		if workRequest != "" {
			return workRequest
		}
		return "Не указано"
	}
}

// AdminBookingView — карточка записи для админа.
type AdminBookingView struct {
	AppointmentID uuid.UUID
	Status        string
	WorkType      string
	WorkRequest   string
	SlotDisplay   string
	ClientName    string
	ClientVkID    int
	CarBrand      string
	CarModel      string
	LicensePlate  string
}

// WorkLabel — работы для карточки.
func (v AdminBookingView) WorkLabel() string {
	return WorkTypeLabel(v.WorkType, v.WorkRequest)
}

// StatusLabel — статус по-русски.
func (v AdminBookingView) StatusLabel() string {
	switch v.Status {
	case AppointmentStatusPending:
		return "ожидает"
	case AppointmentStatusConfirmed:
		return "подтверждена"
	case AppointmentStatusCanceled:
		return "отменена"
	case AppointmentStatusCompleted:
		return "завершена"
	default:
		return v.Status
	}
}

// CarLabel — авто одной строкой.
func (v AdminBookingView) CarLabel() string {
	return v.CarBrand + " " + v.CarModel + " · " + v.LicensePlate
}

// FormatCard — текст карточки записи.
func (v AdminBookingView) FormatCard() string {
	return "📅 " + v.SlotDisplay + "\n" +
		"👤 " + v.ClientName + "\n" +
		"🚗 " + v.CarLabel() + "\n" +
		"🔧 " + v.WorkLabel() + "\n" +
		"Статус: " + v.StatusLabel()
}
