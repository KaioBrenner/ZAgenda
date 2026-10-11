package handlers

import (
	"errors"
	"net/http"

	"github.com/KaioBrenner/zagenda/backend/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type createServiceRequest struct {
	Name            string `json:"name" binding:"required"`
	Price           int64  `json:"price" binding:"required"`
	DurationMinutes int    `json:"duration_minutes" binding:"required"`
	ReminderDays    int    `json:"reminder_days"`
}

type updateServiceRequest struct {
	Name            *string `json:"name"`
	Price           *int64  `json:"price"`
	DurationMinutes *int    `json:"duration_minutes"`
	ReminderDays    *int    `json:"reminder_days"`
}

func (h *Handler) CreateService(c *gin.Context) {
	tenantID, ok := h.parseUUID(c, "tenantId")
	if !ok {
		return
	}
	if _, ok := h.ensureTenant(c, tenantID); !ok {
		return
	}

	var req createServiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, err.Error())
		return
	}

	service := models.Service{
		TenantID:        tenantID,
		Name:            req.Name,
		Price:           req.Price,
		DurationMinutes: req.DurationMinutes,
		ReminderDays:    req.ReminderDays,
	}

	if err := h.DB.Create(&service).Error; err != nil {
		jsonError(c, http.StatusInternalServerError, "failed to create service")
		return
	}

	c.JSON(http.StatusCreated, service)
}

func (h *Handler) ListServices(c *gin.Context) {
	tenantID, ok := h.parseUUID(c, "tenantId")
	if !ok {
		return
	}
	if _, ok := h.ensureTenant(c, tenantID); !ok {
		return
	}

	var services []models.Service
	if err := h.DB.Where("tenant_id = ?", tenantID).Find(&services).Error; err != nil {
		jsonError(c, http.StatusInternalServerError, "failed to list services")
		return
	}

	if services == nil {
		services = []models.Service{}
	}

	c.JSON(http.StatusOK, services)
}

func (h *Handler) UpdateService(c *gin.Context) {
	tenantID, ok := h.parseUUID(c, "tenantId")
	if !ok {
		return
	}
	id, ok := h.parseUUID(c, "id")
	if !ok {
		return
	}
	if _, ok := h.ensureTenant(c, tenantID); !ok {
		return
	}

	var req updateServiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, err.Error())
		return
	}

	var service models.Service
	if err := h.DB.Where("id = ? AND tenant_id = ?", id, tenantID).First(&service).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			jsonError(c, http.StatusNotFound, "service not found")
			return
		}
		jsonError(c, http.StatusInternalServerError, "failed to load service")
		return
	}

	updates := map[string]interface{}{}
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Price != nil {
		updates["price"] = *req.Price
	}
	if req.DurationMinutes != nil {
		updates["duration_minutes"] = *req.DurationMinutes
	}
	if req.ReminderDays != nil {
		updates["reminder_days"] = *req.ReminderDays
	}

	if len(updates) == 0 {
		c.JSON(http.StatusOK, service)
		return
	}

	if err := h.DB.Model(&service).Updates(updates).Error; err != nil {
		jsonError(c, http.StatusInternalServerError, "failed to update service")
		return
	}

	if err := h.DB.Where("id = ? AND tenant_id = ?", id, tenantID).First(&service).Error; err != nil {
		jsonError(c, http.StatusInternalServerError, "failed to load service")
		return
	}

	c.JSON(http.StatusOK, service)
}

func (h *Handler) DeleteService(c *gin.Context) {
	tenantID, ok := h.parseUUID(c, "tenantId")
	if !ok {
		return
	}
	id, ok := h.parseUUID(c, "id")
	if !ok {
		return
	}
	if _, ok := h.ensureTenant(c, tenantID); !ok {
		return
	}

	result := h.DB.Where("id = ? AND tenant_id = ?", id, tenantID).Delete(&models.Service{})
	if result.Error != nil {
		if isForeignKeyViolation(result.Error) {
			jsonError(c, http.StatusConflict, "service has associated appointments")
			return
		}
		jsonError(c, http.StatusInternalServerError, "failed to delete service")
		return
	}
	if result.RowsAffected == 0 {
		jsonError(c, http.StatusNotFound, "service not found")
		return
	}

	c.Status(http.StatusNoContent)
}
