package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/KaioBrenner/zagenda/backend/internal/models"
	"github.com/KaioBrenner/zagenda/backend/internal/services/scheduling"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type availableSlotsResponse struct {
	AvailableSlots []string `json:"available_slots"`
}

// GetAvailableSlots returns the start times on a given date when the
// professional can perform the service, respecting working hours, pause hours,
// and existing non-canceled appointments.
func (h *Handler) GetAvailableSlots(c *gin.Context) {
	tenantID, ok := h.parseUUID(c, "tenantId")
	if !ok {
		return
	}
	professionalID, ok := h.parseUUID(c, "professionalId")
	if !ok {
		return
	}

	if _, ok := h.ensureTenant(c, tenantID); !ok {
		return
	}

	date := c.Query("date")
	if date == "" {
		jsonError(c, http.StatusBadRequest, "date is required")
		return
	}
	if _, err := time.Parse("2006-01-02", date); err != nil {
		jsonError(c, http.StatusBadRequest, "invalid date")
		return
	}

	serviceIDStr := c.Query("serviceId")
	if serviceIDStr == "" {
		jsonError(c, http.StatusBadRequest, "serviceId is required")
		return
	}
	serviceID, err := uuid.Parse(serviceIDStr)
	if err != nil {
		jsonError(c, http.StatusBadRequest, "invalid serviceId")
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

	slots, err := scheduling.GetAvailableSlots(h.DB, professionalID.String(), serviceID.String(), date)
	if err != nil {
		switch {
		case errors.Is(err, scheduling.ErrServiceNotFound):
			jsonError(c, http.StatusNotFound, "service not found")
		case errors.Is(err, scheduling.ErrProfessionalNotFound):
			jsonError(c, http.StatusNotFound, "professional not found")
		case errors.Is(err, scheduling.ErrInvalidDate):
			jsonError(c, http.StatusBadRequest, "invalid date")
		case errors.Is(err, scheduling.ErrInvalidDuration):
			jsonError(c, http.StatusBadRequest, "invalid service duration")
		case errors.Is(err, scheduling.ErrInvalidWorkingHours):
			jsonError(c, http.StatusBadRequest, "invalid working hours")
		case errors.Is(err, scheduling.ErrInvalidPauseHours):
			jsonError(c, http.StatusBadRequest, "invalid pause hours")
		default:
			jsonError(c, http.StatusInternalServerError, "failed to compute available slots")
		}
		return
	}

	if slots == nil {
		slots = []string{}
	}

	c.JSON(http.StatusOK, availableSlotsResponse{AvailableSlots: slots})
}
