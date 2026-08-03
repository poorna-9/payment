package handler

import (
	service "github.com/poorna-9/payment/internal/services"

	"github.com/gin-gonic/gin"
)

type OTPHandler struct {
	svc *service.AuthorizationService
}

func NewOTPHandler(svc *service.AuthorizationService) *OTPHandler {
	return &OTPHandler{svc: svc}
}

type PaymentAuthorizeRequest struct {
	OrderID     string `json:"order_id"`
	CardNumber  string `json:"card_number"`
	CVV         string `json:"cvv"`
	ExpiryMonth int    `json:"expiry_month"`
	ExpiryYear  int    `json:"expiry_year"`
}

func (h *PaymentHandler) Authorize(c *gin.Context) {
	var req PaymentAuthorizeRequest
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

type ConfirmOTPRequest struct {
	OTPReference string `json:"otp_reference"`
	Code         string `json:"code"`
}

func (h *PaymentHandler) ConfirmOTP(c *gin.Context) {
	var req ConfirmOTPRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	result, newerr := h.svc.ConfirmPayment(c.Request.Context(), req.OTPReference, req.Code)
	if newerr != nil {
		c.JSON(400, gin.H{"error": newerr.Error()})
		return
	}
	c.JSON(200, result)
}
