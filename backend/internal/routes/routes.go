package routes

import (
	"net/http"

	"github.com/KaioBrenner/zagenda/backend/internal/handlers"
	"github.com/KaioBrenner/zagenda/backend/internal/services/whatsapp"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Register(r *gin.Engine, db *gorm.DB, wa whatsapp.Client) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	h := handlers.New(db, wa)
	v1 := r.Group("/api/v1")
	{
		v1.POST("/tenants", h.CreateTenant)
		v1.GET("/tenants/:tenantId", h.GetTenant)
		v1.GET("/tenants/slug/:slug", h.GetTenantBySlug)
		v1.PUT("/tenants/:tenantId", h.UpdateTenant)
		v1.POST("/tenants/:tenantId/whatsapp/connect", h.ConnectWhatsApp)

		v1.POST("/appointments", h.CreateAppointment)

		v1.POST("/tenants/:tenantId/professionals", h.CreateProfessional)
		v1.GET("/tenants/:tenantId/professionals", h.ListProfessionals)
		v1.PUT("/tenants/:tenantId/professionals/:id", h.UpdateProfessional)
		v1.DELETE("/tenants/:tenantId/professionals/:id", h.DeleteProfessional)
		v1.GET("/tenants/:tenantId/professionals/:professionalId/available-slots", h.GetAvailableSlots)

		v1.POST("/tenants/:tenantId/services", h.CreateService)
		v1.GET("/tenants/:tenantId/services", h.ListServices)
		v1.PUT("/tenants/:tenantId/services/:id", h.UpdateService)
		v1.DELETE("/tenants/:tenantId/services/:id", h.DeleteService)
	}
}
