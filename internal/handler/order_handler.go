package handler

import (
	"github.com/gin-gonic/gin"
	service "github.com/poorna-9/payment/internal/services"
)

type OrderHandler struct {
	orderService *service.OrderService
}

func NewOrderHandler(orderService *service.OrderService) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

type CreateOrderRequest struct {
	APIKey      string `json:"api_key"`
	APISecret   string `json:"api_secret"`
	AmountCents int64  `json:"amount_cents"`
	Currency    string `json:"currency"`
	Receipt     string `json:"receipt"`
	CallbackURL string `json:"callback_url"`
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req CreateOrderRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	result, newerr := h.orderService.CreateOrder(c.Request.Context(), req.APIKey, req.APISecret, req.AmountCents, req.Currency, req.Receipt, req.CallbackURL)
	if newerr != nil {
		c.JSON(400, gin.H{"error": newerr.Error()})
		return
	}

	c.JSON(200, gin.H{
		"order_id":     result.Order.ID,
		"session_id":   result.SessionID,
		"amount_cents": result.Order.AmountCents,
		"currency":     result.Order.Currency,
		"status":       result.Order.Status,
	})
}

func (h *OrderHandler) GetOrderStatus(c *gin.Context) {
	orderID := c.Param("order_id")

	order, err := h.orderService.GetOrder(orderID)
	if err != nil {
		c.JSON(404, gin.H{"error": "order not found"})
		return
	}

	c.JSON(200, gin.H{
		"order_id":     order.ID,
		"status":       order.Status,
		"amount_cents": order.AmountCents,
		"currency":     order.Currency,
		"receipt":      order.Receipt,
	})
}
