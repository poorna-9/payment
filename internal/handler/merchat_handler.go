package handler

import (
	service "github.com/poorna-9/payment/internal/services"

	"github.com/gin-gonic/gin"
)

type MerchantHandler struct {
	svc *service.MerchantService
}

func NewMerchantHandler(svc *service.MerchantService) *MerchantHandler {
	return &MerchantHandler{svc: svc}
}

type RegisterMerchantRequest struct {
	Name       string `json:"name"`
	WebhookURL string `json:"webhook_url"`
}

func (h *MerchantHandler) RegisterMerchant(c *gin.Context) {
	var req RegisterMerchantRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	creds, newerr := h.svc.RegisterMerchant(req.Name, req.WebhookURL)
	if newerr != nil {
		c.JSON(400, gin.H{"error": newerr.Error()})
		return
	}
	// api_secret is shown here exactly once — this response is the only
	// place it will ever appear again.
	c.JSON(200, creds)
}
