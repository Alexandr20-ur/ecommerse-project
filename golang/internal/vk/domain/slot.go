package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	SlotStatusFree     = "free"
	SlotStatusBooked   = "booked"
	SlotStatusCanceled = "canceled"
)

// Slot — рабочее окно сервиса.
type Slot struct {
	ID        uuid.UUID `json:"id"`
	SlotDate  time.Time `json:"slot_date"`
	StartTime time.Time `json:"start_time"` // дата+время начала (для удобства в Go)
	EndTime   time.Time `json:"end_time"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// LabelForButton — короткий текст для callback-кнопки.
func (s *Slot) LabelForButton() string {
	return s.SlotDate.Format("02.01") + " " + s.StartTime.Format("15:04")
}

// DisplayString — человекочитаемая дата/время для сообщений.
func (s *Slot) DisplayString() string {
	return s.SlotDate.Format("02.01.2006") + " в " + s.StartTime.Format("15:04")
}
