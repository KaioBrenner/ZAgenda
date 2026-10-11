package scheduling

import (
	"errors"
	"testing"
	"time"

	"gorm.io/gorm"
)

func mustLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

func mustTime(loc *time.Location, year int, month time.Month, day, hour, min int) time.Time {
	return time.Date(year, month, day, hour, min, 0, 0, loc)
}

func TestBuildSlots(t *testing.T) {
	loc := mustLocation("America/Sao_Paulo")

	tests := []struct {
		name         string
		workStart    string
		workEnd      string
		pauseStart   string
		pauseEnd     string
		duration     int
		appointments []appointmentInterval
		want         []string
	}{
		{
			name:      "full day without pause or appointments",
			workStart: "08:00",
			workEnd:   "18:00",
			duration:  40,
			want: []string{
				"08:00", "08:40", "09:20", "10:00", "10:40", "11:20",
				"12:00", "12:40", "13:20", "14:00", "14:40", "15:20",
				"16:00", "16:40", "17:20",
			},
		},
		{
			name:       "lunch break excludes overlapping slots",
			workStart:  "08:00",
			workEnd:    "18:00",
			pauseStart: "12:00",
			pauseEnd:   "13:00",
			duration:   40,
			want: []string{
				"08:00", "08:40", "09:20", "10:00", "10:40", "11:20",
				"13:20", "14:00", "14:40", "15:20", "16:00", "16:40", "17:20",
			},
		},
		{
			name:      "existing appointment blocks slot",
			workStart: "08:00",
			workEnd:   "18:00",
			duration:  40,
			appointments: []appointmentInterval{
				{Start: mustTime(loc, 2026, 10, 10, 9, 0), End: mustTime(loc, 2026, 10, 10, 9, 40)},
			},
			want: []string{
				"08:00", "10:00", "10:40", "11:20", "12:00", "12:40",
				"13:20", "14:00", "14:40", "15:20", "16:00", "16:40", "17:20",
			},
		},
		{
			name:      "adjacent appointment does not block next slot",
			workStart: "08:00",
			workEnd:   "10:00",
			duration:  40,
			appointments: []appointmentInterval{
				{Start: mustTime(loc, 2026, 10, 10, 8, 0), End: mustTime(loc, 2026, 10, 10, 8, 40)},
			},
			want: []string{"08:40", "09:20"},
		},
		{
			name:      "slot ending exactly at work end is included",
			workStart: "08:00",
			workEnd:   "09:00",
			duration:  60,
			want:      []string{"08:00"},
		},
		{
			name:      "partial slot at end is dropped",
			workStart: "08:00",
			workEnd:   "09:00",
			duration:  40,
			want:      []string{"08:00"},
		},
		{
			name:       "appointment and lunch together",
			workStart:  "08:00",
			workEnd:    "18:00",
			pauseStart: "12:00",
			pauseEnd:   "13:00",
			duration:   60,
			appointments: []appointmentInterval{
				{Start: mustTime(loc, 2026, 10, 10, 9, 0), End: mustTime(loc, 2026, 10, 10, 11, 0)},
			},
			want: []string{
				"08:00", "11:00", "13:00", "14:00", "15:00", "16:00", "17:00",
			},
		},
		{
			name:      "all slots busy returns empty slice",
			workStart: "08:00",
			workEnd:   "10:00",
			duration:  60,
			appointments: []appointmentInterval{
				{Start: mustTime(loc, 2026, 10, 10, 8, 0), End: mustTime(loc, 2026, 10, 10, 10, 0)},
			},
			want: []string{},
		},
		{
			name:      "no appointments and no pause",
			workStart: "14:00",
			workEnd:   "16:00",
			duration:  30,
			want:      []string{"14:00", "14:30", "15:00", "15:30"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			work := &hoursWindowTimes{
				Start: mustTime(loc, 2026, 10, 10, hour(tt.workStart), minute(tt.workStart)),
				End:   mustTime(loc, 2026, 10, 10, hour(tt.workEnd), minute(tt.workEnd)),
			}

			var pause *hoursWindowTimes
			if tt.pauseStart != "" {
				pause = &hoursWindowTimes{
					Start: mustTime(loc, 2026, 10, 10, hour(tt.pauseStart), minute(tt.pauseStart)),
					End:   mustTime(loc, 2026, 10, 10, hour(tt.pauseEnd), minute(tt.pauseEnd)),
				}
			}

			got := buildSlots(work, pause, tt.duration, tt.appointments)
			if !slicesEqual(got, tt.want) {
				t.Fatalf("buildSlots() = %v, want %v", got, tt.want)
			}
			if got == nil {
				t.Fatal("buildSlots() returned nil slice, want empty slice")
			}
		})
	}
}

func TestOverlaps(t *testing.T) {
	base := time.Date(2026, 10, 10, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name                              string
		aStart, aEnd, bStart, bEnd        time.Time
		want                              bool
	}{
		{
			name:   "partial overlap",
			aStart: base.Add(0 * time.Hour), aEnd: base.Add(2 * time.Hour),
			bStart: base.Add(1 * time.Hour), bEnd: base.Add(3 * time.Hour),
			want:   true,
		},
		{
			name:   "adjacent no overlap",
			aStart: base.Add(0 * time.Hour), aEnd: base.Add(1 * time.Hour),
			bStart: base.Add(1 * time.Hour), bEnd: base.Add(2 * time.Hour),
			want:   false,
		},
		{
			name:   "one contains the other",
			aStart: base.Add(1 * time.Hour), aEnd: base.Add(2 * time.Hour),
			bStart: base.Add(0 * time.Hour), bEnd: base.Add(3 * time.Hour),
			want:   true,
		},
		{
			name:   "no overlap",
			aStart: base.Add(0 * time.Hour), aEnd: base.Add(1 * time.Hour),
			bStart: base.Add(2 * time.Hour), bEnd: base.Add(3 * time.Hour),
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := overlaps(tt.aStart, tt.aEnd, tt.bStart, tt.bEnd); got != tt.want {
				t.Fatalf("overlaps() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseHoursWindow(t *testing.T) {
	loc := mustLocation("America/Sao_Paulo")
	date := mustTime(loc, 2026, 10, 10, 0, 0)

	tests := []struct {
		name    string
		raw     string
		wantErr bool
	}{
		{name: "valid", raw: `{"start":"08:00","end":"18:00"}`, wantErr: false},
		{name: "missing start", raw: `{"end":"18:00"}`, wantErr: true},
		{name: "invalid clock", raw: `{"start":"25:00","end":"18:00"}`, wantErr: true},
		{name: "start after end", raw: `{"start":"18:00","end":"08:00"}`, wantErr: true},
		{name: "equal start and end", raw: `{"start":"08:00","end":"08:00"}`, wantErr: true},
		{name: "invalid json", raw: `not-json`, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseHoursWindow([]byte(tt.raw), date, loc)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseHoursWindow() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGetAvailableSlots_InputValidation(t *testing.T) {
	// A nil DB is sufficient for these paths because validation fails before
	// any database access.
	db := (*gorm.DB)(nil)

	tests := []struct {
		name           string
		professionalID string
		serviceID      string
		targetDate     string
		wantErr        error
	}{
		{
			name:           "invalid professional id",
			professionalID: "not-a-uuid",
			serviceID:      "a0b1c2d3-e4f5-6789-0123-456789abcdef",
			targetDate:     "2026-10-10",
			wantErr:        ErrInvalidProfessionalID,
		},
		{
			name:           "invalid service id",
			professionalID: "a0b1c2d3-e4f5-6789-0123-456789abcdef",
			serviceID:      "not-a-uuid",
			targetDate:     "2026-10-10",
			wantErr:        ErrInvalidServiceID,
		},
		{
			name:           "invalid date",
			professionalID: "a0b1c2d3-e4f5-6789-0123-456789abcdef",
			serviceID:      "a0b1c2d3-e4f5-6789-0123-456789abcdef",
			targetDate:     "10-10-2026",
			wantErr:        ErrInvalidDate,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := GetAvailableSlots(db, tt.professionalID, tt.serviceID, tt.targetDate)
			if err == nil {
				t.Fatal("expected error")
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func hour(clock string) int {
	return int(clock[0]-'0')*10 + int(clock[1]-'0')
}

func minute(clock string) int {
	return int(clock[3]-'0')*10 + int(clock[4]-'0')
}

func slicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
