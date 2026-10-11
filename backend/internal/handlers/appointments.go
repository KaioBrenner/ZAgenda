package handlers

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/KaioBrenner/zagenda/backend/internal/models"
	"github.com/KaioBrenner/zagenda/backend/internal/services/scheduling"
	"github.com/KaioBrenner/zagenda/backend/internal/services/whatsapp"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const startTimeLayout = "2006-01-02T15:04:05"
const saoPauloLocation = "America/Sao_Paulo"

type createAppointmentRequest struct {
	TenantID       string `json:"tenant_id" binding:"required"`
	ProfessionalID string `json:"professional_id" binding:"required"`
	ServiceID      string `json:"service_id" binding:"required"`
	CustomerName   string `json:"customer_name" binding:"required"`
	CustomerPhone  string `json:"customer_phone" binding:"required"`
	StartTime      string `json:"start_time" binding:"required"`
}

func (h *Handler) CreateAppointment(c *gin.Context) {
	var req createAppointmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, err.Error())
		return
	}

	tenantID, err := uuid.Parse(req.TenantID)
	if err != nil {
		jsonError(c, http.StatusBadRequest, "invalid tenant_id")
		return
	}
	professionalID, err := uuid.Parse(req.ProfessionalID)
	if err != nil {
		jsonError(c, http.StatusBadRequest, "invalid professional_id")
		return
	}
	serviceID, err := uuid.Parse(req.ServiceID)
	if err != nil {
		jsonError(c, http.StatusBadRequest, "invalid service_id")
		return
	}

	loc, err := time.LoadLocation(saoPauloLocation)
	if err != nil {
		jsonError(c, http.StatusInternalServerError, "failed to load timezone")
		return
	}

	startTime, err := time.ParseInLocation(startTimeLayout, req.StartTime, loc)
	if err != nil {
		jsonError(c, http.StatusBadRequest, "invalid start_time")
		return
	}

	tenant, ok := h.ensureTenant(c, tenantID)
	if !ok {
		return
	}

	var professional models.Professional
	if err := h.DB.Where("id = ? AND tenant_id = ?", professionalID, tenantID).First(&professional).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			jsonError(c, http.StatusNotFound, "professional not found")
			return
		}
		jsonError(c, http.StatusInternalServerError, "failed to load professional")
		return
	}

	var service models.Service
	if err := h.DB.Where("id = ? AND tenant_id = ?", serviceID, tenantID).First(&service).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			jsonError(c, http.StatusNotFound, "service not found")
			return
		}
		jsonError(c, http.StatusInternalServerError, "failed to load service")
		return
	}

	dateKey := startTime.Format("2006-01-02")

	err = h.DB.Transaction(func(tx *gorm.DB) error {
		slots, err := scheduling.GetAvailableSlots(tx, professionalID.String(), serviceID.String(), dateKey)
		if err != nil {
			return fmt.Errorf("compute available slots: %w", err)
		}

		selectedSlot := startTime.Format("15:04")
		if !contains(slots, selectedSlot) {
			return errSlotUnavailable
		}

		customer, err := findOrCreateCustomer(tx, tenantID, strings.TrimSpace(req.CustomerPhone), strings.TrimSpace(req.CustomerName))
		if err != nil {
			return fmt.Errorf("find or create customer: %w", err)
		}

		appointment := models.Appointment{
			TenantID:       tenantID,
			ProfessionalID: professionalID,
			CustomerID:     customer.ID,
			ServiceID:      serviceID,
			StartTime:      startTime,
			EndTime:        startTime.Add(time.Duration(service.DurationMinutes) * time.Minute),
			Status:         models.AppointmentStatusScheduled,
		}

		if err := tx.Create(&appointment).Error; err != nil {
			return fmt.Errorf("create appointment: %w", err)
		}

		return nil
	})

	if err != nil {
		if errors.Is(err, errSlotUnavailable) {
			jsonError(c, http.StatusConflict, "slot no longer available")
			return
		}
		jsonError(c, http.StatusInternalServerError, "failed to create appointment")
		return
	}

	dispatchWhatsAppConfirmation(h.WhatsApp, tenant, req.CustomerName, req.CustomerPhone, service.Name, professional.Name, startTime)

	c.JSON(http.StatusCreated, gin.H{"status": "confirmed"})
}

var errSlotUnavailable = errors.New("slot no longer available")

func findOrCreateCustomer(tx *gorm.DB, tenantID uuid.UUID, phone, name string) (*models.Customer, error) {
	var customer models.Customer
	err := tx.Where("tenant_id = ? AND phone = ?", tenantID, phone).First(&customer).Error
	if err == nil {
		if customer.Name != name && name != "" {
			customer.Name = name
			if err := tx.Save(&customer).Error; err != nil {
				return nil, err
			}
		}
		return &customer, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	customer = models.Customer{
		TenantID: tenantID,
		Name:     name,
		Phone:    phone,
	}
	if err := tx.Create(&customer).Error; err != nil {
		return nil, err
	}
	return &customer, nil
}

func contains(items []string, target string) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

func dispatchWhatsAppConfirmation(
	wa whatsapp.Client,
	tenant *models.Tenant,
	customerName,
	customerPhone,
	serviceName,
	professionalName string,
	startTime time.Time,
) {
	if wa == nil || tenant == nil || tenant.WhatsAppInstanceName == "" {
		return
	}

	toPhone := normalizePhoneForWhatsApp(customerPhone)
	if toPhone == "" {
		log.Printf("whatsapp confirmation skipped for tenant %s: empty normalized phone", tenant.ID)
		return
	}

	message := formatBookingConfirmation(customerName, serviceName, professionalName, tenant.Name, startTime)

	instanceName := tenant.WhatsAppInstanceName
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := wa.SendTextMessage(ctx, instanceName, toPhone, message); err != nil {
			log.Printf("whatsapp confirmation failed for tenant %s: %v", tenant.ID, err)
		}
	}()
}

func formatBookingConfirmation(customerName, serviceName, professionalName, tenantName string, startTime time.Time) string {
	return fmt.Sprintf(
		"✅ *Booking Confirmed!*\n\nHi %s, your appointment for *%s* with *%s* at *%s* is confirmed for *%s* at *%s*.",
		strings.TrimSpace(customerName),
		strings.TrimSpace(serviceName),
		strings.TrimSpace(professionalName),
		strings.TrimSpace(tenantName),
		startTime.Format("02/01/2006"),
		startTime.Format("15:04"),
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
