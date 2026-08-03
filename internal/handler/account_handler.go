package handler

import (
	service "github.com/poorna-9/payment/internal/services"

	"github.com/gin-gonic/gin"
)

type AccountHandler struct {
	svc *service.AccountService
}

func NewAccountHandler(svc *service.AccountService) *AccountHandler {
	return &AccountHandler{svc: svc}
}

type CreateAccountRequest struct {
	OwnerName      string `json:"owner_name"`
	BranchID       string `json:"branch_id"`
	OpeningBalance int64  `json:"opening_balance_cents"`
}

func (h *AccountHandler) CreateAccount(c *gin.Context) {
	var req CreateAccountRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	newerr := h.svc.CreateAccount(req.OwnerName, req.BranchID, req.OpeningBalance)
	if newerr != nil {
		c.JSON(400, gin.H{"error": newerr.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "account created"})
}

func (h *AccountHandler) GetAccountByID(c *gin.Context) {
	accountID := c.Param("id")
	account, err := h.svc.GetAccountByID(accountID)
	if err != nil {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, account)
}

type UpdateAccountRequest struct {
	OwnerName string `json:"owner_name"`
	BranchID  string `json:"branch_id"`
}

func (h *AccountHandler) UpdateAccount(c *gin.Context) {
	accountID := c.Param("id")
	var req UpdateAccountRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	newerr := h.svc.UpdateAccount(req.OwnerName, req.BranchID, accountID)
	if newerr != nil {
		c.JSON(400, gin.H{"error": newerr.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "account updated"})
}

func (h *AccountHandler) DeleteAccount(c *gin.Context) {
	accountID := c.Param("id")
	err := h.svc.DeleteAccount(accountID)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "account deleted"})
}

func (h *AccountHandler) GetAccountsByBranch(c *gin.Context) {
	branchID := c.Param("branch_id")
	accounts, err := h.svc.GetAccountsByBranch(branchID)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, accounts)
}

func (h *AccountHandler) GetAccountBalance(c *gin.Context) {
	accountID := c.Param("id")
	balance, err := h.svc.GetAccountBalance(accountID)
	if err != nil {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"account_id": accountID, "balance_cents": balance})
}
