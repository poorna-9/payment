package handler

import (
	service "github.com/poorna-9/payment/internal/services"

	"github.com/gin-gonic/gin"
)

type BranchHandler struct {
	svc *service.BranchService
}

func NewBranchHandler(svc *service.BranchService) *BranchHandler {
	return &BranchHandler{svc: svc}
}

type CreateBranchRequest struct {
	Name     string `json:"name"`
	Address  string `json:"address"`
	Code     string `json:"code"`
	IFSC     string `json:"ifsc"`
	MICR     string `json:"micr"`
	Contact  string `json:"contact"`
	Email    string `json:"email"`
	District string `json:"district"`
	State    string `json:"state"`
	Country  string `json:"country"`
}

func (h *BranchHandler) CreateBranch(c *gin.Context) {
	var req CreateBranchRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	newerr := h.svc.CreateBranch(req.Name, req.Address, req.Code, req.IFSC, req.MICR, req.Contact, req.Email, req.District, req.State, req.Country)
	if newerr != nil {
		c.JSON(400, gin.H{"error": newerr.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "branch created"})
}

func (h *BranchHandler) GetBranchByID(c *gin.Context) {
	branchID := c.Param("id")
	branch, err := h.svc.GetBranchByID(branchID)
	if err != nil {
		c.JSON(404, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, branch)
}

func (h *BranchHandler) UpdateBranch(c *gin.Context) {
	branchID := c.Param("id")
	var req CreateBranchRequest
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	newerr := h.svc.UpdateBranch(req.Name, req.Address, req.Code, req.IFSC, req.MICR, req.Contact, req.Email, req.District, req.State, req.Country, branchID)
	if newerr != nil {
		c.JSON(400, gin.H{"error": newerr.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "branch updated"})
}

func (h *BranchHandler) DeleteBranch(c *gin.Context) {
	branchID := c.Param("id")
	err := h.svc.DeleteBranch(branchID)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "branch deleted"})
}

func (h *BranchHandler) GetAllBranches(c *gin.Context) {
	branches, err := h.svc.GetAllBranches()
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, branches)
}

func (h *BranchHandler) GetBranchesByDistrict(c *gin.Context) {
	district := c.Query("district")
	branches, err := h.svc.GetBranchesByDistrict(district)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, branches)
}

func (h *BranchHandler) GetBranchesByState(c *gin.Context) {
	state := c.Query("state")
	branches, err := h.svc.GetBranchesByState(state)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, branches)
}

func (h *BranchHandler) GetBranchesByCountry(c *gin.Context) {
	country := c.Query("country")
	branches, err := h.svc.GetBranchesByCountry(country)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, branches)
}

func (h *BranchHandler) GetBranchesByIFSC(c *gin.Context) {
	ifsc := c.Query("ifsc")
	branches, err := h.svc.GetBranchesByIFSC(ifsc)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, branches)
}
