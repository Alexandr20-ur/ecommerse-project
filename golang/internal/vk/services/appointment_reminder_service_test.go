package services

import (
	"ecommerce/internal/vk/domain"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestFormatVisitReminder(t *testing.T) {
	b := domain.AdminBookingView{
		AppointmentID: uuid.New(),
		WorkType:      domain.WorkTypeOil,
		SlotDisplay:   "19.12.2026 в 10:00",
		CarBrand:      "Toyota",
		CarModel:      "Camry",
		LicensePlate:  "А123БВ",
	}

	got := FormatVisitReminder(b, "АвтоМастер", "Ижевск")
	wantParts := []string{
		"Напоминание: завтра у вас запись на ТО.",
		"📅 19.12.2026 в 10:00",
		"🚗 Toyota Camry · А123БВ",
		"🔧 Замена масла",
		"Ждём вас в АвтоМастер (Ижевск)!",
	}
	for _, part := range wantParts {
		if !strings.Contains(got, part) {
			t.Fatalf("message missing %q\nfull:\n%s", part, got)
		}
	}
}

func TestTomorrowIn(t *testing.T) {
	loc := time.FixedZone("MSK+1", 4*3600)
	now := time.Date(2026, 12, 18, 23, 30, 0, 0, loc)
	got := TomorrowIn(now, loc)
	want := time.Date(2026, 12, 19, 0, 0, 0, 0, loc)
	if !got.Equal(want) {
		t.Fatalf("TomorrowIn = %v, want %v", got, want)
	}
}
