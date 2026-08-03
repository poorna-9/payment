package router

import (
	"github.com/poorna-9/payment/internal/handler"

	"github.com/gin-gonic/gin"
)

func New(
	accountH *handler.AccountHandler,
	cardH *handler.CardHandler,
	branchH *handler.BranchHandler,
	merchantH *handler.MerchantHandler,
	orderH *handler.OrderHandler,
	checkoutH *handler.CheckoutHandler,
	paymentH *handler.PaymentHandler,
	settlementH *handler.SettlementHandler,
) *gin.Engine {
	r := gin.Default()

	accounts := r.Group("/accounts")
	{
		accounts.POST("", accountH.CreateAccount)
		accounts.GET("/:id", accountH.GetAccountByID)
		accounts.PUT("/:id", accountH.UpdateAccount)
		accounts.DELETE("/:id", accountH.DeleteAccount)
		accounts.GET("/:id/balance", accountH.GetAccountBalance)
		accounts.GET("/branch/:branch_id", accountH.GetAccountsByBranch)
	}

	cards := r.Group("/cards")
	{
		cards.POST("", cardH.IssueCard)
		cards.GET("/:number", cardH.GetCardByNumber)
		cards.PATCH("/:number/status", cardH.UpdateCardStatus)
		cards.GET("/account/:account_id", cardH.GetCardsByAccount)
	}

	branches := r.Group("/branches")
	{
		branches.POST("", branchH.CreateBranch)
		branches.GET("", branchH.GetAllBranches)
		branches.GET("/:id", branchH.GetBranchByID)
		branches.PUT("/:id", branchH.UpdateBranch)
		branches.DELETE("/:id", branchH.DeleteBranch)
		branches.GET("/search/district", branchH.GetBranchesByDistrict)
		branches.GET("/search/state", branchH.GetBranchesByState)
		branches.GET("/search/country", branchH.GetBranchesByCountry)
		branches.GET("/search/ifsc", branchH.GetBranchesByIFSC)
	}

	settlements := r.Group("/settlements")
	{
		settlements.POST("/run", settlementH.RunSettlement)
		settlements.POST("/settle-one", settlementH.SettleOne)
		settlements.GET("/merchant/:merchant_id", settlementH.GetSettlementHistory)
	}

	r.POST("/merchants", merchantH.RegisterMerchant)
	r.POST("/orders", orderH.CreateOrder)
	r.GET("/orders/:order_id", orderH.GetOrderStatus)
	r.POST("/checkout/:order_id", checkoutH.OpenCheckout)
	r.POST("/payments/authorize", paymentH.Authorize)
	r.POST("/payments/authorize", paymentH.Authorize)
	r.POST("/payments/confirm-otp", paymentH.ConfirmOTP)
	return r
}
