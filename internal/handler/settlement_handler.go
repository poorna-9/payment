package handler

import (
	"time"

	"github.com/gin-gonic/gin"
	service "github.com/poorna-9/payment/internal/services"
)

type SettlementHandler struct {
	svc *service.SettlementService
}

func NewSettlementHandler(svc *service.SettlementService) *SettlementHandler {
	return &SettlementHandler{svc: svc}
}

func (h *SettlementHandler) RunSettlement(c *gin.Context) {
	completed, errs := h.svc.RunWeeklySettlement()

	errStrings := make([]string, 0, len(errs))
	for _, e := range errs {
		errStrings = append(errStrings, e.Error())
	}

	c.JSON(200, gin.H{
		"settled_count": len(completed),
		"settlements":   completed,
		"errors":        errStrings,
	})
}

type SettleOneRequest struct {
	MerchantID string `json:"merchant_id"`
}

func (h *SettlementHandler) SettleOne(c *gin.Context) {
	var req SettleOneRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	periodEnd := time.Now()
	periodStart := periodEnd.AddDate(0, 0, -7)

	settlement, newerr := h.svc.SettleMerchant(req.MerchantID, periodStart, periodEnd)
	if newerr != nil {
		c.JSON(400, gin.H{"error": newerr.Error()})
		return
	}
	c.JSON(200, settlement)
}

func (h *SettlementHandler) GetSettlementHistory(c *gin.Context) {
	merchantID := c.Param("merchant_id")
	settlements, err := h.svc.GetSettlementHistory(merchantID)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, settlements)
}
