package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

const (
	ActItemTypeWork = "work"
	ActItemTypePart = "part"
)

// Act — электронный акт выполненных работ.
type Act struct {
	ID            uuid.UUID  `json:"id"`
	CarID         uuid.UUID  `json:"car_id"`
	AppointmentID *uuid.UUID `json:"appointment_id,omitempty"`
	ActNumber     string     `json:"act_number"`
	ServiceDate   time.Time  `json:"service_date"`
	ServiceName   string     `json:"service_name"`
	ServiceCity   string     `json:"service_city"`
	TotalAmount   float64    `json:"total_amount"`
	WarrantyMonths int       `json:"warranty_months"`
	PDFKey        string     `json:"pdf_url"`
	ReceiptKey    string     `json:"receipt_key"`
	CreatedAt     time.Time  `json:"created_at"`
	Items         []ActItem  `json:"items,omitempty"`
}

// ActItem — строка работы или запчасти.
type ActItem struct {
	ID        uuid.UUID `json:"id"`
	ActID     uuid.UUID `json:"act_id"`
	ItemType  string    `json:"item_type"`
	Name      string    `json:"name"`
	Price     float64   `json:"price"`
	Quantity  int       `json:"quantity"`
	Total     float64   `json:"total"`
	CreatedAt time.Time `json:"created_at"`
}

// DraftItem — черновик строки до сохранения акта.
type DraftItem struct {
	ItemType string  `json:"item_type"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Quantity int     `json:"quantity"`
}

func (d DraftItem) LineTotal() float64 {
	qty := d.Quantity
	if qty < 1 {
		qty = 1
	}
	return d.Price * float64(qty)
}

// SumDraftItems — сумма черновика.
func SumDraftItems(items []DraftItem) float64 {
	var sum float64
	for _, it := range items {
		sum += it.LineTotal()
	}
	return sum
}

// ActListItem — краткая строка для списка актов клиента.
type ActListItem struct {
	ID          uuid.UUID
	ActNumber   string
	ServiceDate time.Time
	TotalAmount float64
	CarLabel    string
}

func (a ActListItem) Display() string {
	return fmt.Sprintf("№%s · %s · %.0f ₽", a.ActNumber, a.ServiceDate.Format("02.01.2006"), a.TotalAmount)
}

const (
	TempAdminActAppointmentID = "admin_act_appointment_id"
	TempAdminActWorksJSON     = "admin_act_works"
	TempAdminActPartsJSON     = "admin_act_parts"
)
