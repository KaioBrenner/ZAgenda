package handlers

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type connectWhatsAppResponse struct {
	QRCodeBase64 string `json:"qr_code_base64"`
}

// ConnectWhatsApp creates an Evolution API instance for the tenant and returns
// the QR code needed to pair WhatsApp.
func (h *Handler) ConnectWhatsApp(c *gin.Context) {
	tenantID, ok := h.parseUUID(c, "tenantId")
	if !ok {
		return
	}

	tenant, ok := h.ensureTenant(c, tenantID)
	if !ok {
		return
	}

	instanceName := fmt.Sprintf("instance_tenant_%s", tenantID.String())

	qr, err := h.WhatsApp.CreateInstanceAndGetQR(c.Request.Context(), instanceName)
	if err != nil {
		log.Printf("evolution create/connect failed for tenant %s: %v", tenantID, err)
		jsonError(c, http.StatusBadGateway, "failed to connect to WhatsApp service")
		return
	}

	if tenant.WhatsAppInstanceName != instanceName {
		if err := h.DB.Model(tenant).Update("whatsapp_instance_name", instanceName).Error; err != nil {
			log.Printf("failed to save whatsapp instance name for tenant %s: %v", tenantID, err)
			jsonError(c, http.StatusInternalServerError, "failed to save WhatsApp connection")
			return
		}
	}

	c.JSON(http.StatusOK, connectWhatsAppResponse{QRCodeBase64: qr})
}
