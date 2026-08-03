package handler

import (
	"github.com/gin-gonic/gin"
	service "github.com/poorna-9/payment/internal/services"
)

type CheckoutHandler struct {
	orderService *service.OrderService
}

func NewCheckoutHandler(orderService *service.OrderService) *CheckoutHandler {
	return &CheckoutHandler{orderService: orderService}
}

type CheckoutRequest struct {
	SessionID string `json:"session_id"`
}

func (h *CheckoutHandler) OpenCheckout(c *gin.Context) {
	orderID := c.Param("order_id")

	var req CheckoutRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	if req.SessionID == "" {
		c.JSON(400, gin.H{"error": "session_id is required"})
		return
	}

	order, newerr := h.orderService.ValidateCheckoutSession(c.Request.Context(), orderID, req.SessionID)
	if newerr != nil {
		c.JSON(403, gin.H{"error": newerr.Error()})
		return
	}

	c.JSON(200, gin.H{
		"order_id":     order.ID,
		"amount_cents": order.AmountCents,
		"currency":     order.Currency,
		"status":       order.Status,
	})
}
