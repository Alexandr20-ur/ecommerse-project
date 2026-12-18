package domain

import (
	"time"

	"github.com/google/uuid"
)

const (
	ReminderTypeTO = "TO"

	ReminderStatusPending  = "pending"
	ReminderStatusSent     = "sent"
	ReminderStatusCanceled = "canceled"

	// TOIntervalMonths — интервал между напоминаниями о плановом ТО.
	TOIntervalMonths = 6
)

// Reminder — напоминание по авто (плановое ТО и т.п.).
type Reminder struct {
	ID           uuid.UUID  `json:"id"`
	CarID        uuid.UUID  `json:"car_id"`
	ReminderType string     `json:"reminder_type"`
	DueDate      time.Time  `json:"due_date"`
	Status       string     `json:"status"`
	SnoozeUntil  *time.Time `json:"snooze_until,omitempty"`
	SentAt       *time.Time `json:"sent_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

// TODueView — запись для рассылки «пора на ТО».
type TODueView struct {
	ReminderID   uuid.UUID
	CarID        uuid.UUID
	DueDate      time.Time
	ClientVkID   int
	CarBrand     string
	CarModel     string
	LicensePlate string
}

func (v TODueView) CarLabel() string {
	return v.CarBrand + " " + v.CarModel + " · " + v.LicensePlate
}
