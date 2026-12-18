package services

import (
	"ecommerce/internal/vk/domain"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestFormatTODueReminder(t *testing.T) {
	v := domain.TODueView{
		ReminderID:   uuid.New(),
		CarBrand:     "Kia",
		CarModel:     "Rio",
		LicensePlate: "В456СД",
	}
	got := FormatTODueReminder(v, "АвтоМастер", "Ижевск")
	for _, part := range []string{
		"Пора пройти плановое ТО.",
		"🚗 Kia Rio · В456СД",
		"АвтоМастер (Ижевск)",
	} {
		if !strings.Contains(got, part) {
			t.Fatalf("missing %q in:\n%s", part, got)
		}
	}
}

func TestTodayIn(t *testing.T) {
	loc := time.FixedZone("MSK+1", 4*3600)
	now := time.Date(2026, 12, 18, 23, 30, 0, 0, loc)
	got := TodayIn(now, loc)
	want := time.Date(2026, 12, 18, 0, 0, 0, 0, loc)
	if !got.Equal(want) {
		t.Fatalf("TodayIn = %v, want %v", got, want)
	}
}
