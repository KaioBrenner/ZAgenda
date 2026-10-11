package jobs

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"
	"unicode"

	"github.com/KaioBrenner/zagenda/backend/internal/models"
	"github.com/KaioBrenner/zagenda/backend/internal/services/whatsapp"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

const saoPauloLocation = "America/Sao_Paulo"

// StartCronScheduler initializes and starts the reminder cron jobs.
// It runs beside the HTTP API and must be stopped on graceful shutdown.
func StartCronScheduler(db *gorm.DB, wa whatsapp.Client) *cron.Cron {
	loc, err := time.LoadLocation(saoPauloLocation)
	if err != nil {
		log.Fatalf("failed to load timezone %s: %v", saoPauloLocation, err)
	}

	c := cron.New(
		cron.WithLocation(loc),
		cron.WithChain(cron.Recover(cron.DefaultLogger)),
	)

	_, err = c.AddFunc("0 8 * * *", func() {
		log.Println("running daily appointment reminders")
		RunDailyReminders(db, wa)
	})
	if err != nil {
		log.Fatalf("failed to schedule daily reminders: %v", err)
	}

	_, err = c.AddFunc("0 10 * * *", func() {
		log.Println("running customer retention reminders")
		RunRetentionReminders(db, wa)
	})
	if err != nil {
		log.Fatalf("failed to schedule retention reminders: %v", err)
	}

	c.Start()
	return c
}

// RunDailyReminders sends WhatsApp reminders for appointments scheduled today.
func RunDailyReminders(db *gorm.DB, wa whatsapp.Client) {
	loc, err := time.LoadLocation(saoPauloLocation)
	if err != nil {
		log.Printf("daily reminders failed to load timezone: %v", err)
		return
	}

	start, end := dayBounds(time.Now().In(loc), loc)

	var appointments []models.Appointment
	if err := db.Preload("Customer").Preload("Service").Preload("Tenant").
		Where("status = ? AND start_time >= ? AND start_time < ?",
			models.AppointmentStatusScheduled, start, end).
		Find(&appointments).Error; err != nil {
		log.Printf("daily reminders failed to query appointments: %v", err)
		return
	}

	for i, appt := range appointments {
		if i > 0 {
			time.Sleep(2 * time.Second)
		}
		dispatchReminder(wa, appt.Tenant, appt.Customer, formatDailyReminder(appt))
	}
}

// RunRetentionReminders sends WhatsApp retention nudges for appointments whose
// StartTime plus the service's ReminderDays equals today.
func RunRetentionReminders(db *gorm.DB, wa whatsapp.Client) {
	loc, err := time.LoadLocation(saoPauloLocation)
	if err != nil {
		log.Printf("retention reminders failed to load timezone: %v", err)
		return
	}

	now := time.Now().In(loc)

	var reminderDays []int
	if err := db.Model(&models.Service{}).
		Where("reminder_days > 0").
		Distinct("reminder_days").
		Pluck("reminder_days", &reminderDays).Error; err != nil {
		log.Printf("retention reminders failed to list reminder days: %v", err)
		return
	}

	for _, days := range reminderDays {
		start, end := dayBounds(now.AddDate(0, 0, -days), loc)

		var appointments []models.Appointment
		if err := db.Preload("Customer").Preload("Service").Preload("Tenant").
			Joins("JOIN services ON services.id = appointments.service_id").
			Where("appointments.status <> ?", models.AppointmentStatusCanceled).
			Where("services.reminder_days = ?", days).
			Where("appointments.start_time >= ? AND appointments.start_time < ?", start, end).
			Find(&appointments).Error; err != nil {
			log.Printf("retention reminders failed to query appointments for reminder_days=%d: %v", days, err)
			continue
		}

		for i, appt := range appointments {
			if i > 0 {
				time.Sleep(2 * time.Second)
			}
			dispatchReminder(wa, appt.Tenant, appt.Customer, formatRetentionReminder(appt))
		}
	}
}

// dayBounds returns the [start, end) bounds for the calendar day of t in loc.
func dayBounds(t time.Time, loc *time.Location) (time.Time, time.Time) {
	start := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
	end := start.AddDate(0, 0, 1)
	return start, end
}

func dispatchReminder(wa whatsapp.Client, tenant models.Tenant, customer models.Customer, message string) {
	if wa == nil || tenant.WhatsAppInstanceName == "" {
		return
	}

	toPhone := normalizePhoneForWhatsApp(customer.Phone)
	if toPhone == "" {
		log.Printf("reminder skipped for tenant %s: empty normalized phone", tenant.ID)
		return
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := wa.SendTextMessage(ctx, tenant.WhatsAppInstanceName, toPhone, message); err != nil {
			log.Printf("reminder failed for tenant %s customer %s: %v", tenant.ID, customer.ID, err)
		}
	}()
}

func formatDailyReminder(appt models.Appointment) string {
	return fmt.Sprintf(
		"🔔 *Reminder!* Hi %s, your %s is scheduled for today at %s at %s. See you soon!",
		strings.TrimSpace(appt.Customer.Name),
		strings.TrimSpace(appt.Service.Name),
		appt.StartTime.Format("15:04"),
		strings.TrimSpace(appt.Tenant.Name),
	)
}

func formatRetentionReminder(appt models.Appointment) string {
	return fmt.Sprintf(
		"👋 Hi %s! It's been a while since your last %s at %s. How about scheduling a new time? Tap here to book: https://meusaas.com/%s",
		strings.TrimSpace(appt.Customer.Name),
		strings.TrimSpace(appt.Service.Name),
		strings.TrimSpace(appt.Tenant.Name),
		strings.TrimSpace(appt.Tenant.Slug),
	)
}

func normalizePhoneForWhatsApp(phone string) string {
	digits := strings.Builder{}
	for _, r := range phone {
		if unicode.IsDigit(r) {
			digits.WriteRune(r)
		}
	}
	normalized := digits.String()

	if len(normalized) == 10 || len(normalized) == 11 {
		return "55" + normalized
	}

	return normalized
}
