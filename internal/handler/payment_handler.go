package handler

import (
	"github.com/gin-gonic/gin"
	service "github.com/poorna-9/payment/internal/services"
)

type PaymentHandler struct {
	svc *service.AuthorizationService
}

func NewPaymentHandler(svc *service.AuthorizationService) *PaymentHandler {
	return &PaymentHandler{svc: svc}
}

type AuthorizeRequest struct {
	OrderID     string `json:"order_id"`
	CardNumber  string `json:"card_number"`
	CVV         string `json:"cvv"`
	ExpiryMonth int    `json:"expiry_month"`
	ExpiryYear  int    `json:"expiry_year"`
}

func (h *PaymentHandler) AuthorizePayment(c *gin.Context) {
	var req AuthorizeRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	result, newerr := h.svc.Authorize(service.AuthorizeRequest{
		OrderID:     req.OrderID,
		CardNumber:  req.CardNumber,
		CVV:         req.CVV,
		ExpiryMonth: req.ExpiryMonth,
		ExpiryYear:  req.ExpiryYear,
	})
	if newerr != nil {
		c.JSON(400, gin.H{"error": newerr.Error()})
		return
	}
	c.JSON(200, result)
}
