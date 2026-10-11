package jobs

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/KaioBrenner/zagenda/backend/internal/models"
	"github.com/google/uuid"
)

type fakeWhatsAppClient struct {
	calls []fakeSendCall
	err   error
}

type fakeSendCall struct {
	InstanceName string
	ToPhone      string
	Message      string
}

func (f *fakeWhatsAppClient) CreateInstanceAndGetQR(ctx context.Context, instanceName string) (string, error) {
	return "", nil
}

func (f *fakeWhatsAppClient) SendTextMessage(ctx context.Context, instanceName string, toPhone string, message string) error {
	f.calls = append(f.calls, fakeSendCall{InstanceName: instanceName, ToPhone: toPhone, Message: message})
	return f.err
}

func mustLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

func TestFormatDailyReminder(t *testing.T) {
	loc := mustLocation(saoPauloLocation)
	startTime := time.Date(2026, 10, 15, 14, 30, 0, 0, loc)

	appt := models.Appointment{
		StartTime: startTime,
		Customer:  models.Customer{Name: "Maria"},
		Service:   models.Service{Name: "Manicure"},
		Tenant:    models.Tenant{Name: "Bella Unhas"},
	}

	got := formatDailyReminder(appt)
	want := "🔔 *Reminder!* Hi Maria, your Manicure is scheduled for today at 14:30 at Bella Unhas. See you soon!"
	if got != want {
		t.Errorf("formatDailyReminder() = %q, want %q", got, want)
	}
}

func TestFormatDailyReminder_TrimsWhitespace(t *testing.T) {
	loc := mustLocation(saoPauloLocation)
	startTime := time.Date(2026, 10, 15, 9, 0, 0, 0, loc)

	appt := models.Appointment{
		StartTime: startTime,
		Customer:  models.Customer{Name: "  Maria  "},
		Service:   models.Service{Name: "  Manicure  "},
		Tenant:    models.Tenant{Name: "  Bella Unhas  "},
	}

	got := formatDailyReminder(appt)
	if !strings.Contains(got, "Hi Maria, your Manicure") || !strings.Contains(got, "at Bella Unhas.") {
		t.Errorf("expected trimmed names in message, got %q", got)
	}
}

func TestFormatRetentionReminder(t *testing.T) {
	appt := models.Appointment{
		Customer: models.Customer{Name: "Maria"},
		Service:  models.Service{Name: "Manicure"},
		Tenant:   models.Tenant{Name: "Bella Unhas", Slug: "bella-unhas"},
	}

	got := formatRetentionReminder(appt)
	want := "👋 Hi Maria! It's been a while since your last Manicure at Bella Unhas. How about scheduling a new time? Tap here to book: https://meusaas.com/bella-unhas"
	if got != want {
		t.Errorf("formatRetentionReminder() = %q, want %q", got, want)
	}
}

func TestDayBounds(t *testing.T) {
	loc := mustLocation(saoPauloLocation)
	now := time.Date(2026, 10, 15, 14, 30, 0, 0, loc)

	start, end := dayBounds(now, loc)

	wantStart := time.Date(2026, 10, 15, 0, 0, 0, 0, loc)
	wantEnd := time.Date(2026, 10, 16, 0, 0, 0, 0, loc)

	if !start.Equal(wantStart) {
		t.Errorf("dayBounds start = %v, want %v", start, wantStart)
	}
	if !end.Equal(wantEnd) {
		t.Errorf("dayBounds end = %v, want %v", end, wantEnd)
	}
}

func TestDispatchReminder_SkipsWhenInstanceNameEmpty(t *testing.T) {
	wa := &fakeWhatsAppClient{}
	tenant := models.Tenant{ID: uuid.New(), Name: "Bella Unhas", WhatsAppInstanceName: ""}
	customer := models.Customer{Name: "Maria", Phone: "11999999999"}

	dispatchReminder(wa, tenant, customer, "hello")

	if len(wa.calls) != 0 {
		t.Errorf("expected no calls, got %d", len(wa.calls))
	}
}

func TestDispatchReminder_SkipsWhenPhoneEmpty(t *testing.T) {
	wa := &fakeWhatsAppClient{}
	tenant := models.Tenant{ID: uuid.New(), Name: "Bella Unhas", WhatsAppInstanceName: "instance_1"}
	customer := models.Customer{Name: "Maria", Phone: ""}

	dispatchReminder(wa, tenant, customer, "hello")

	if len(wa.calls) != 0 {
		t.Errorf("expected no calls, got %d", len(wa.calls))
	}
}

func TestDispatchReminder_NormalizesPhoneAndSends(t *testing.T) {
	wa := &fakeWhatsAppClient{}
	tenant := models.Tenant{ID: uuid.New(), Name: "Bella Unhas", WhatsAppInstanceName: "instance_1"}
	customer := models.Customer{Name: "Maria", Phone: "(11) 99999-9999"}

	dispatchReminder(wa, tenant, customer, "hello")

	// goroutine may not have run yet; give it a moment
	time.Sleep(50 * time.Millisecond)

	if len(wa.calls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(wa.calls))
	}
	if wa.calls[0].InstanceName != "instance_1" {
		t.Errorf("instance = %q, want instance_1", wa.calls[0].InstanceName)
	}
	if wa.calls[0].ToPhone != "5511999999999" {
		t.Errorf("phone = %q, want 5511999999999", wa.calls[0].ToPhone)
	}
	if wa.calls[0].Message != "hello" {
		t.Errorf("message = %q, want hello", wa.calls[0].Message)
	}
}

func TestDispatchReminder_ContinuesAfterSendError(t *testing.T) {
	wa := &fakeWhatsAppClient{err: errors.New("boom")}
	tenant := models.Tenant{ID: uuid.New(), Name: "Bella Unhas", WhatsAppInstanceName: "instance_1"}
	customer := models.Customer{Name: "Maria", Phone: "11999999999"}

	// Should not panic.
	dispatchReminder(wa, tenant, customer, "hello")
	time.Sleep(50 * time.Millisecond)

	if len(wa.calls) != 1 {
		t.Errorf("expected 1 attempted call, got %d", len(wa.calls))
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
