package handler

import (
	"github.com/poorna-9/payment/internal/models"
	service "github.com/poorna-9/payment/internal/services"

	"github.com/gin-gonic/gin"
)

type CardHandler struct {
	svc *service.CardService
}

func NewCardHandler(svc *service.CardService) *CardHandler {
	return &CardHandler{svc: svc}
}

type IssueCardRequest struct {
	AccountID string `json:"account_id"`
	Network   string `json:"network"`
}

func (h *CardHandler) IssueCard(c *gin.Context) {
	var req IssueCardRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	card, newerr := h.svc.IssueCard(req.AccountID, models.Network(req.Network))
	if newerr != nil {
		c.JSON(400, gin.H{"error": newerr.Error()})
		return
	}
	c.JSON(200, card)
}

func (h *CardHandler) GetCardByNumber(c *gin.Context) {
	cardNumber := c.Param("number")
	card, err := h.svc.GetCardByID(cardNumber)
	if err != nil {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, card)
}

type UpdateCardStatusRequest struct {
	Status string `json:"status"`
}

func (h *CardHandler) UpdateCardStatus(c *gin.Context) {
	cardNumber := c.Param("number")
	var req UpdateCardStatusRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	newerr := h.svc.UpdateCardStatus(cardNumber, models.CardStatus(req.Status))
	if newerr != nil {
		c.JSON(400, gin.H{"error": newerr.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "card status updated"})
}

func (h *CardHandler) GetCardsByAccount(c *gin.Context) {
	accountID := c.Param("account_id")
	cards, err := h.svc.GetCardByAccountID(accountID)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, cards)
}
