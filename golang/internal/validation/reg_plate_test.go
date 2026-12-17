package validation

import "testing"

func TestNormalizePlate_LatinToCyrillic(t *testing.T) {
	got := NormalizePlate("c029mc18")
	want := "С029МС18"
	if got != want {
		t.Fatalf("NormalizePlate = %q, want %q", got, want)
	}
}

func TestIsValidPlate(t *testing.T) {
	tests := []struct {
		in   string
		want bool
	}{
		{"С029МС18", true},
		{"c029mc18", true},
		{"А123ВЕ777", true},
		{"123", false},
		{"HELLO", false},
		{"А12ВЕ77", false},
		{"А123БВ77", false}, // Б недопустима в госномере РФ
	}

	for _, tt := range tests {
		if got := IsValidPlate(tt.in); got != tt.want {
			t.Errorf("IsValidPlate(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}
