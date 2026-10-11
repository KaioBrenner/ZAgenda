package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/KaioBrenner/zagenda/backend/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type createTenantRequest struct {
	Name  string `json:"name" binding:"required"`
	Phone string `json:"phone" binding:"required"`
}

type updateTenantRequest struct {
	Name               *string                   `json:"name"`
	Phone              *string                   `json:"phone"`
	SubscriptionStatus *models.SubscriptionStatus `json:"subscription_status"`
}

func (h *Handler) CreateTenant(c *gin.Context) {
	var req createTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, err.Error())
		return
	}

	tenant := models.Tenant{
		Name:               req.Name,
		Slug:               generateUniqueSlug(h.DB, req.Name),
		Phone:              req.Phone,
		SubscriptionStatus: models.SubscriptionStatusTrial,
	}

	if err := h.DB.Create(&tenant).Error; err != nil {
		jsonError(c, http.StatusInternalServerError, "failed to create tenant")
		return
	}

	c.JSON(http.StatusCreated, tenant)
}

func (h *Handler) GetTenantBySlug(c *gin.Context) {
	slug := strings.TrimSpace(c.Param("slug"))
	if slug == "" {
		jsonError(c, http.StatusBadRequest, "slug is required")
		return
	}

	var tenant models.Tenant
	if err := h.DB.First(&tenant, "slug = ?", slug).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			jsonError(c, http.StatusNotFound, "tenant not found")
			return
		}
		jsonError(c, http.StatusInternalServerError, "failed to load tenant")
		return
	}

	c.JSON(http.StatusOK, tenant)
}

func (h *Handler) GetTenant(c *gin.Context) {
	id, ok := h.parseUUID(c, "tenantId")
	if !ok {
		return
	}

	var tenant models.Tenant
	if err := h.DB.First(&tenant, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			jsonError(c, http.StatusNotFound, "tenant not found")
			return
		}
		jsonError(c, http.StatusInternalServerError, "failed to load tenant")
		return
	}

	c.JSON(http.StatusOK, tenant)
}

func (h *Handler) UpdateTenant(c *gin.Context) {
	id, ok := h.parseUUID(c, "tenantId")
	if !ok {
		return
	}

	var req updateTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, err.Error())
		return
	}

	if req.SubscriptionStatus != nil {
		switch *req.SubscriptionStatus {
		case models.SubscriptionStatusTrial, models.SubscriptionStatusActive:
		default:
			jsonError(c, http.StatusBadRequest, "invalid subscription_status")
			return
		}
	}

	var tenant models.Tenant
	if err := h.DB.First(&tenant, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			jsonError(c, http.StatusNotFound, "tenant not found")
			return
		}
		jsonError(c, http.StatusInternalServerError, "failed to load tenant")
		return
	}

	updates := map[string]interface{}{}
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Phone != nil {
		updates["phone"] = *req.Phone
	}
	if req.SubscriptionStatus != nil {
		updates["subscription_status"] = *req.SubscriptionStatus
	}

	if len(updates) == 0 {
		c.JSON(http.StatusOK, tenant)
		return
	}

	if err := h.DB.Model(&tenant).Updates(updates).Error; err != nil {
		jsonError(c, http.StatusInternalServerError, "failed to update tenant")
		return
	}

	if err := h.DB.First(&tenant, "id = ?", id).Error; err != nil {
		jsonError(c, http.StatusInternalServerError, "failed to load tenant")
		return
	}

	c.JSON(http.StatusOK, tenant)
}
