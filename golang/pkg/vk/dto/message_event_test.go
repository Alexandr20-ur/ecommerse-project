package dto

import (
	"ecommerce/internal/vk/enums"
	"encoding/json"
	"testing"
)

func TestPayload_UnmarshalWithSlotID(t *testing.T) {
	raw := `{"action":"BookSlot","id":"11111111-1111-1111-1111-111111111111"}`

	var payload Payload
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		t.Fatal(err)
	}

	if payload.Action != enums.BookSlot {
		t.Fatalf("action = %q, want BookSlot", payload.Action)
	}
	if payload.ID != "11111111-1111-1111-1111-111111111111" {
		t.Fatalf("id = %q", payload.ID)
	}
}

func TestEventData_SnackbarJSON(t *testing.T) {
	data := EventData{Type: "show_snackbar", Text: "Готово"}
	b, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}

	got := string(b)
	want := `{"type":"show_snackbar","text":"Готово"}`
	if got != want {
		t.Fatalf("json = %s, want %s", got, want)
	}
}
