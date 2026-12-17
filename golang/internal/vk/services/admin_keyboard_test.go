package services

import (
	"ecommerce/internal/vk/domain"
	"ecommerce/internal/vk/enums"
	"ecommerce/pkg/vk/dto"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

func TestBuildBookingActionsKeyboard_ByStatus(t *testing.T) {
	s := &AdminService{}
	id := uuid.New()

	pending := s.BuildBookingActionsKeyboard(id, domain.AppointmentStatusPending)
	if !keyboardHasAction(t, pending, enums.AdminConfirm.String()) {
		t.Fatal("pending must have Confirm")
	}
	if keyboardHasAction(t, pending, enums.AdminComplete.String()) {
		t.Fatal("pending must not have Complete")
	}

	confirmed := s.BuildBookingActionsKeyboard(id, domain.AppointmentStatusConfirmed)
	if keyboardHasAction(t, confirmed, enums.AdminConfirm.String()) {
		t.Fatal("confirmed must not have Confirm")
	}
	if !keyboardHasAction(t, confirmed, enums.AdminComplete.String()) {
		t.Fatal("confirmed must have Complete")
	}

	completed := s.BuildBookingActionsKeyboard(id, domain.AppointmentStatusCompleted)
	if keyboardHasAction(t, completed, enums.AdminConfirm.String()) ||
		keyboardHasAction(t, completed, enums.AdminComplete.String()) ||
		keyboardHasAction(t, completed, enums.AdminCancel.String()) {
		t.Fatal("completed must only allow messaging")
	}
	if !keyboardHasAction(t, completed, enums.AdminMessage.String()) {
		t.Fatal("completed must have Message")
	}
}

func keyboardHasAction(t *testing.T, kb *dto.Keyboard, action string) bool {
	t.Helper()
	for _, row := range kb.Buttons {
		for _, btn := range row {
			var payload map[string]string
			if err := json.Unmarshal([]byte(btn.Action.Payload), &payload); err != nil {
				t.Fatalf("payload: %v", err)
			}
			if payload["action"] == action {
				return true
			}
		}
	}
	return false
}
