package domain

import (
	"testing"
	"time"
)

func TestSlot_LabelForButton(t *testing.T) {
	slot := Slot{
		SlotDate:  time.Date(2026, 12, 20, 0, 0, 0, 0, time.Local),
		StartTime: time.Date(2026, 12, 20, 10, 0, 0, 0, time.Local),
	}

	got := slot.LabelForButton()
	want := "20.12 10:00"
	if got != want {
		t.Fatalf("LabelForButton = %q, want %q", got, want)
	}
}

func TestSlot_DisplayString(t *testing.T) {
	slot := Slot{
		SlotDate:  time.Date(2026, 12, 20, 0, 0, 0, 0, time.Local),
		StartTime: time.Date(2026, 12, 20, 14, 0, 0, 0, time.Local),
	}

	got := slot.DisplayString()
	want := "20.12.2026 в 14:00"
	if got != want {
		t.Fatalf("DisplayString = %q, want %q", got, want)
	}
}
