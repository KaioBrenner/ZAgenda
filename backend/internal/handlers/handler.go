package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/KaioBrenner/zagenda/backend/internal/models"
	"github.com/KaioBrenner/zagenda/backend/internal/services/whatsapp"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Handler struct {
	DB       *gorm.DB
	WhatsApp whatsapp.Client
}

func New(db *gorm.DB, wa whatsapp.Client) *Handler {
	return &Handler{DB: db, WhatsApp: wa}
}

func (h *Handler) parseUUID(c *gin.Context, param string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(param))
	if err != nil {
		jsonError(c, http.StatusBadRequest, "invalid "+param)
		return uuid.Nil, false
	}
	return id, true
}

func jsonError(c *gin.Context, status int, msg string) {
	c.JSON(status, gin.H{"error": msg})
}

func (h *Handler) ensureTenant(c *gin.Context, tenantID uuid.UUID) (*models.Tenant, bool) {
	var tenant models.Tenant
	if err := h.DB.First(&tenant, "id = ?", tenantID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			jsonError(c, http.StatusNotFound, "tenant not found")
			return nil, false
		}
		jsonError(c, http.StatusInternalServerError, "failed to load tenant")
		return nil, false
	}
	return &tenant, true
}

func isForeignKeyViolation(err error) bool {
	return err != nil && strings.Contains(err.Error(), "foreign key constraint")
}
