package scheduling

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/KaioBrenner/zagenda/backend/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Sentinel errors returned by GetAvailableSlots. The handler maps them to HTTP
// status codes without resorting to string matching.
var (
	ErrInvalidDate         = errors.New("invalid date")
	ErrInvalidServiceID    = errors.New("invalid service id")
	ErrInvalidProfessionalID = errors.New("invalid professional id")
	ErrServiceNotFound     = errors.New("service not found")
	ErrProfessionalNotFound  = errors.New("professional not found")
	ErrInvalidWorkingHours = errors.New("invalid working hours")
	ErrInvalidPauseHours   = errors.New("invalid pause hours")
	ErrInvalidDuration     = errors.New("invalid service duration")
)

const (
	dateLayout  = "2006-01-02"
	clockLayout = "15:04"
)

// hoursWindow is the expected JSON shape for working_hours and pause_hours.
type hoursWindow struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

// appointmentInterval is a minimal read-only view of an appointment for overlap
// checks.
type appointmentInterval struct {
	Start time.Time
	End   time.Time
}

// GetAvailableSlots returns the start times ("HH:MM") on targetDate when the
// professional can perform the service. It respects working hours, pause hours,
// and existing non-canceled appointments.
func GetAvailableSlots(db *gorm.DB, professionalID string, serviceID string, targetDate string) ([]string, error) {
	profID, err := uuid.Parse(professionalID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidProfessionalID, err)
	}

	svcID, err := uuid.Parse(serviceID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidServiceID, err)
	}

	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		return nil, fmt.Errorf("load location: %w", err)
	}

	date, err := time.ParseInLocation(dateLayout, targetDate, loc)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidDate, err)
	}

	var service models.Service
	if err := db.First(&service, "id = ?", svcID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrServiceNotFound
		}
		return nil, fmt.Errorf("load service: %w", err)
	}

	if service.DurationMinutes <= 0 {
		return nil, ErrInvalidDuration
	}

	var professional models.Professional
	if err := db.First(&professional, "id = ?", profID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrProfessionalNotFound
		}
		return nil, fmt.Errorf("load professional: %w", err)
	}

	workWindow, err := parseHoursWindow(professional.WorkingHours, date, loc)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidWorkingHours, err)
	}

	var pauseWindow *hoursWindowTimes
	if len(professional.PauseHours) > 0 {
		pause, err := parseHoursWindow(professional.PauseHours, date, loc)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidPauseHours, err)
		}
		pauseWindow = pause
	}

	dayStart := date
	dayEnd := date.AddDate(0, 0, 1)

	var appointments []models.Appointment
	if err := db.Where(
		"professional_id = ? AND status <> ? AND start_time < ? AND end_time > ?",
		profID,
		models.AppointmentStatusCanceled,
		dayEnd,
		dayStart,
	).Find(&appointments).Error; err != nil {
		return nil, fmt.Errorf("load appointments: %w", err)
	}

	intervals := make([]appointmentInterval, 0, len(appointments))
	for _, a := range appointments {
		intervals = append(intervals, appointmentInterval{Start: a.StartTime, End: a.EndTime})
	}

	return buildSlots(workWindow, pauseWindow, service.DurationMinutes, intervals), nil
}

// hoursWindowTimes is hoursWindow resolved to absolute times on a given date.
type hoursWindowTimes struct {
	Start time.Time
	End   time.Time
}

// parseHoursWindow unmarshals a JSONB window and resolves its clock strings to
// absolute times on the supplied date in loc.
func parseHoursWindow(raw []byte, date time.Time, loc *time.Location) (*hoursWindowTimes, error) {
	if len(raw) == 0 {
		return nil, errors.New("missing")
	}

	var window hoursWindow
	if err := json.Unmarshal(raw, &window); err != nil {
		return nil, err
	}

	start, err := parseClock(date, window.Start, loc)
	if err != nil {
		return nil, fmt.Errorf("start: %w", err)
	}
	end, err := parseClock(date, window.End, loc)
	if err != nil {
		return nil, fmt.Errorf("end: %w", err)
	}

	if !end.After(start) {
		return nil, errors.New("end must be after start")
	}

	return &hoursWindowTimes{Start: start, End: end}, nil
}

// parseClock combines a date-only time with a "HH:MM" clock string in loc.
func parseClock(date time.Time, clock string, loc *time.Location) (time.Time, error) {
	parsed, err := time.ParseInLocation(clockLayout, clock, loc)
	if err != nil {
		return time.Time{}, err
	}
	return time.Date(
		date.Year(), date.Month(), date.Day(),
		parsed.Hour(), parsed.Minute(), 0, 0,
		loc,
	), nil
}

// overlaps reports whether two half-open intervals share any instant.
func overlaps(aStart, aEnd, bStart, bEnd time.Time) bool {
	return aStart.Before(bEnd) && aEnd.After(bStart)
}

// buildSlots generates candidate slot start times and filters out those that
// overlap the pause window or any existing appointment. It never returns nil;
// an empty result is []string{}.
func buildSlots(
	work *hoursWindowTimes,
	pause *hoursWindowTimes,
	durationMinutes int,
	appointments []appointmentInterval,
) []string {
	duration := time.Duration(durationMinutes) * time.Minute
	slots := make([]string, 0)

	// Safety cap: at most one slot per minute in a 24-hour day.
	const maxSlots = 24 * 60

	slotStart := work.Start
	for count := 0; count < maxSlots; count++ {
		slotEnd := slotStart.Add(duration)
		if slotEnd.After(work.End) {
			break
		}

		available := true
		if pause != nil && overlaps(slotStart, slotEnd, pause.Start, pause.End) {
			available = false
		}
		if available {
			for _, a := range appointments {
				if overlaps(slotStart, slotEnd, a.Start, a.End) {
					available = false
					break
				}
			}
		}

		if available {
			slots = append(slots, slotStart.Format(clockLayout))
		}

		slotStart = slotEnd
	}

	return slots
}
