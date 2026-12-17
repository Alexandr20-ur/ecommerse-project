package domain

import (
	"strings"
	"testing"
)

func TestWorkTypeLabel(t *testing.T) {
	if got := WorkTypeLabel(WorkTypeOil, ""); got != "Замена масла" {
		t.Fatalf("oil = %q", got)
	}
	if got := WorkTypeLabel(WorkTypeCustom, "Колодки"); got != "Колодки" {
		t.Fatalf("custom = %q", got)
	}
}

func TestAdminBookingView_FormatCard(t *testing.T) {
	v := AdminBookingView{
		SlotDisplay:  "20.12.2026 в 10:00",
		ClientName:   "Александр",
		CarBrand:     "Kia",
		CarModel:     "Sorento",
		LicensePlate: "C029MC18",
		WorkType:     WorkTypeInspection,
		Status:       AppointmentStatusPending,
	}
	got := v.FormatCard()
	for _, part := range []string{"Александр", "Kia Sorento", "Первичный осмотр", "ожидает"} {
		if !strings.Contains(got, part) {
			t.Fatalf("card missing %q: %q", part, got)
		}
	}
}

func TestUser_IsAdmin(t *testing.T) {
	if (&User{Role: RoleClient}).IsAdmin() {
		t.Fatal("client must not be admin")
	}
	if !(&User{Role: RoleAdmin}).IsAdmin() {
		t.Fatal("admin expected")
	}
}
