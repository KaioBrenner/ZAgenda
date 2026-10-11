package handlers

import (
	"strings"
	"testing"
	"time"
)

func TestFormatBookingConfirmation(t *testing.T) {
	loc, err := time.LoadLocation(saoPauloLocation)
	if err != nil {
		t.Fatalf("load location: %v", err)
	}

	startTime := time.Date(2026, 10, 15, 14, 30, 0, 0, loc)

	got := formatBookingConfirmation(
		"Maria",
		"Manicure",
		"Joana",
		"Bella Unhas",
		startTime,
	)

	want := "✅ *Booking Confirmed!*\n\nHi Maria, your appointment for *Manicure* with *Joana* at *Bella Unhas* is confirmed for *15/10/2026* at *14:30*."
	if got != want {
		t.Fatalf("formatBookingConfirmation() = %q, want %q", got, want)
	}
}

func TestFormatBookingConfirmation_TrimsWhitespace(t *testing.T) {
	loc, err := time.LoadLocation(saoPauloLocation)
	if err != nil {
		t.Fatalf("load location: %v", err)
	}

	startTime := time.Date(2026, 10, 15, 9, 0, 0, 0, loc)

	got := formatBookingConfirmation(
		"  Maria  ",
		"  Manicure  ",
		"  Joana  ",
		"  Bella Unhas  ",
		startTime,
	)

	if !strings.Contains(got, "Hi Maria, your appointment for *Manicure*") {
		t.Fatalf("expected trimmed names in message, got %q", got)
	}
}

func TestNormalizePhoneForWhatsApp(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"11999999999", "5511999999999"},
		{"(11) 99999-9999", "5511999999999"},
		{"+55 11 99999-9999", "5511999999999"},
		{"5511999999999", "5511999999999"},
		{"1133224455", "551133224455"},
		{"12345", "12345"},
		{"", ""},
		{"abc", ""},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := normalizePhoneForWhatsApp(tt.input)
			if got != tt.want {
				t.Errorf("normalizePhoneForWhatsApp(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
