package domain

import "time"

type ServiceRecord struct {
	Date        time.Time `json:"date"`
	Description string    `json:"description"`
}
