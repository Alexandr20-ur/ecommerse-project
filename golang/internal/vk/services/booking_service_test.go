package services

import (
	"encoding/json"
	"ecommerce/internal/vk/domain"
	"ecommerce/internal/vk/enums"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestBuildSlotsKeyboard_LayoutAndPayload(t *testing.T) {
	s := &BookingService{}
	id1 := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	id2 := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	id3 := uuid.MustParse("33333333-3333-3333-3333-333333333333")
	id4 := uuid.MustParse("44444444-4444-4444-4444-444444444444")

	slots := []domain.Slot{
		{ID: id1, SlotDate: date(2026, 12, 17), StartTime: at(2026, 12, 17, 10)},
		{ID: id2, SlotDate: date(2026, 12, 17), StartTime: at(2026, 12, 17, 12)},
		{ID: id3, SlotDate: date(2026, 12, 17), StartTime: at(2026, 12, 17, 14)},
		{ID: id4, SlotDate: date(2026, 12, 18), StartTime: at(2026, 12, 18, 10)},
	}

	kb := s.BuildSlotsKeyboard(slots, true)
	if !kb.Inline {
		t.Fatal("keyboard must be inline")
	}
	if len(kb.Buttons) != 3 {
		t.Fatalf("rows = %d, want 3 (2 slot rows + custom)", len(kb.Buttons))
	}
	if len(kb.Buttons[0]) != 3 {
		t.Fatalf("first row buttons = %d, want 3", len(kb.Buttons[0]))
	}
	if len(kb.Buttons[1]) != 1 {
		t.Fatalf("second row buttons = %d, want 1", len(kb.Buttons[1]))
	}
	if kb.Buttons[2][0].Action.Label != "Другая дата" {
		t.Fatalf("custom label = %q", kb.Buttons[2][0].Action.Label)
	}

	var payload map[string]string
	if err := json.Unmarshal([]byte(kb.Buttons[0][0].Action.Payload), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["action"] != enums.BookSlot.String() {
		t.Fatalf("action = %q, want BookSlot", payload["action"])
	}
	if payload["id"] != id1.String() {
		t.Fatalf("id = %q, want %s", payload["id"], id1)
	}

	if err := json.Unmarshal([]byte(kb.Buttons[2][0].Action.Payload), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["action"] != enums.BookCustom.String() {
		t.Fatalf("custom action = %q, want BookCustom", payload["action"])
	}
}

func TestBuildSlotsKeyboard_WithoutCustom(t *testing.T) {
	s := &BookingService{}
	kb := s.BuildSlotsKeyboard([]domain.Slot{
		{ID: uuid.New(), SlotDate: date(2026, 12, 20), StartTime: at(2026, 12, 20, 10)},
	}, false)

	if len(kb.Buttons) != 1 {
		t.Fatalf("rows = %d, want 1", len(kb.Buttons))
	}
}

func TestBuildWorksKeyboard_Payloads(t *testing.T) {
	s := &BookingService{}
	kb := s.BuildWorksKeyboard()
	if len(kb.Buttons) != 3 {
		t.Fatalf("rows = %d, want 3", len(kb.Buttons))
	}

	var payload map[string]string
	if err := json.Unmarshal([]byte(kb.Buttons[0][0].Action.Payload), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["action"] != enums.SelectWorkOil.String() {
		t.Fatalf("oil action = %q", payload["action"])
	}
	if err := json.Unmarshal([]byte(kb.Buttons[2][0].Action.Payload), &payload); err != nil {
		t.Fatal(err)
	}
	if payload["action"] != enums.SelectWorkCustom.String() {
		t.Fatalf("custom action = %q", payload["action"])
	}
}

func TestFilterUpcomingSlots(t *testing.T) {
	now := at(2026, 12, 17, 13)

	slots := []domain.Slot{
		{ID: uuid.New(), SlotDate: date(2026, 12, 17), StartTime: at(2026, 12, 17, 10)}, // past
		{ID: uuid.New(), SlotDate: date(2026, 12, 17), StartTime: at(2026, 12, 17, 14)}, // future today
		{ID: uuid.New(), SlotDate: date(2026, 12, 18), StartTime: at(2026, 12, 18, 10)}, // tomorrow
		{ID: uuid.New(), SlotDate: date(2026, 12, 16), StartTime: at(2026, 12, 16, 10)}, // yesterday
	}

	got := FilterUpcomingSlots(slots, now)
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	if got[0].StartTime.Hour() != 14 {
		t.Fatalf("first hour = %d, want 14", got[0].StartTime.Hour())
	}
	if got[1].SlotDate.Day() != 18 {
		t.Fatalf("second day = %d, want 18", got[1].SlotDate.Day())
	}
}

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.Local)
}

func at(y int, m time.Month, d, hour int) time.Time {
	return time.Date(y, m, d, hour, 0, 0, 0, time.Local)
}
