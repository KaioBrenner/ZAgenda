package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/KaioBrenner/zagenda/backend/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type createProfessionalRequest struct {
	Name         string          `json:"name" binding:"required"`
	WorkingHours json.RawMessage `json:"working_hours"`
	PauseHours   json.RawMessage `json:"pause_hours"`
}

type updateProfessionalRequest struct {
	Name         *string          `json:"name"`
	WorkingHours *json.RawMessage `json:"working_hours"`
	PauseHours   *json.RawMessage `json:"pause_hours"`
}

func (h *Handler) CreateProfessional(c *gin.Context) {
	tenantID, ok := h.parseUUID(c, "tenantId")
	if !ok {
		return
	}
	if _, ok := h.ensureTenant(c, tenantID); !ok {
		return
	}

	var req createProfessionalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, err.Error())
		return
	}

	professional := models.Professional{
		TenantID: tenantID,
		Name:     req.Name,
	}
	if len(req.WorkingHours) > 0 {
		professional.WorkingHours = datatypes.JSON(req.WorkingHours)
	}
	if len(req.PauseHours) > 0 {
		professional.PauseHours = datatypes.JSON(req.PauseHours)
	}

	if err := h.DB.Create(&professional).Error; err != nil {
		jsonError(c, http.StatusInternalServerError, "failed to create professional")
		return
	}

	c.JSON(http.StatusCreated, professional)
}

func (h *Handler) ListProfessionals(c *gin.Context) {
	tenantID, ok := h.parseUUID(c, "tenantId")
	if !ok {
		return
	}
	if _, ok := h.ensureTenant(c, tenantID); !ok {
		return
	}

	var professionals []models.Professional
	if err := h.DB.Where("tenant_id = ?", tenantID).Find(&professionals).Error; err != nil {
		jsonError(c, http.StatusInternalServerError, "failed to list professionals")
		return
	}

	if professionals == nil {
		professionals = []models.Professional{}
	}

	c.JSON(http.StatusOK, professionals)
}

func (h *Handler) UpdateProfessional(c *gin.Context) {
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

	var req updateProfessionalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		jsonError(c, http.StatusBadRequest, err.Error())
		return
	}

	var professional models.Professional
	if err := h.DB.Where("id = ? AND tenant_id = ?", id, tenantID).First(&professional).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			jsonError(c, http.StatusNotFound, "professional not found")
			return
		}
		jsonError(c, http.StatusInternalServerError, "failed to load professional")
		return
	}

	updates := map[string]interface{}{}
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.WorkingHours != nil {
		updates["working_hours"] = datatypes.JSON(*req.WorkingHours)
	}
	if req.PauseHours != nil {
		updates["pause_hours"] = datatypes.JSON(*req.PauseHours)
	}

	if len(updates) == 0 {
		c.JSON(http.StatusOK, professional)
		return
	}

	if err := h.DB.Model(&professional).Updates(updates).Error; err != nil {
		jsonError(c, http.StatusInternalServerError, "failed to update professional")
		return
	}

	if err := h.DB.Where("id = ? AND tenant_id = ?", id, tenantID).First(&professional).Error; err != nil {
		jsonError(c, http.StatusInternalServerError, "failed to load professional")
		return
	}

	c.JSON(http.StatusOK, professional)
}

func (h *Handler) DeleteProfessional(c *gin.Context) {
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

	result := h.DB.Where("id = ? AND tenant_id = ?", id, tenantID).Delete(&models.Professional{})
	if result.Error != nil {
		if isForeignKeyViolation(result.Error) {
			jsonError(c, http.StatusConflict, "professional has associated appointments")
			return
		}
		jsonError(c, http.StatusInternalServerError, "failed to delete professional")
		return
	}
	if result.RowsAffected == 0 {
		jsonError(c, http.StatusNotFound, "professional not found")
		return
	}

	c.Status(http.StatusNoContent)
}
