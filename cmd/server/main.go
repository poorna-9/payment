package main

import (
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/poorna-9/payment/internal/config"
	"github.com/poorna-9/payment/internal/handler"
	"github.com/poorna-9/payment/internal/models"
	"github.com/poorna-9/payment/internal/repository"
	"github.com/poorna-9/payment/internal/router"
	service "github.com/poorna-9/payment/internal/services"
)

func seedExternalPayoutAccount(accountRepo *repository.AccountRepository) {
	_, err := accountRepo.GetAccountByID(service.ExternalPayoutAccountID)
	if err == nil {
		return
	}
	account := &models.Account{
		ID:        service.ExternalPayoutAccountID,
		OwnerName: "External Payouts (system account)",
	}
	if err := accountRepo.CreateAccount(account); err != nil {
		log.Fatalf("failed to seed external payout account: %v", err)
	}
	log.Println("seeded external payout account")
}

func startSettlementScheduler(settlementService *service.SettlementService) {
	ticker := time.NewTicker(7 * 24 * time.Hour)
	go func() {
		for range ticker.C {
			completed, errs := settlementService.RunWeeklySettlement()
			log.Printf("settlement run: %d completed, %d errors", len(completed), len(errs))
			for _, e := range errs {
				log.Println("settlement error:", e)
			}
		}
	}()
}

func main() {
	cfg := config.Load()

	db, err := gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect to db: %v", err)
	}
	log.Println("connected to database successfully")

	if err := models.AutoMigrate(db); err != nil {
		log.Fatalf("failed to auto-migrate: %v", err)
	}
	log.Println("all tables migrated successfully")

	redisClient := config.NewRedisClient(cfg)
	log.Println("connected to redis")

	// Repositories
	branchRepo := repository.NewBranchRepository(db)
	accountRepo := repository.NewAccountRepository(db)
	cardRepo := repository.NewCardRepository(db)
	merchantRepo := repository.NewMerchantRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	sessionRepo := repository.NewSessionRepository(redisClient)
	transactionRepo := repository.NewTransactionRepository(db)
	ledgerRepo := repository.NewLedgerRepository(db)
	settlementRepo := repository.NewSettlementRepository(db)
	OTPRepo := repository.NewOTPRepository(redisClient)

	seedExternalPayoutAccount(accountRepo)

	// Services
	branchService := service.NewBranchService(branchRepo)
	accountService := service.NewAccountService(accountRepo)
	cardService := service.NewCardService(cardRepo, accountRepo)
	merchantService := service.NewMerchantService(merchantRepo, accountRepo)
	orderService := service.NewOrderService(orderRepo, merchantRepo, sessionRepo)
	otpService := service.NewOTPService(OTPRepo)
	authorizationService := service.NewAuthorizationService(db, orderRepo, cardRepo, accountRepo, transactionRepo, merchantRepo, otpService)
	ledgerService := service.NewLedgerService(ledgerRepo)
	settlementService := service.NewSettlementService(db, settlementRepo, ledgerService, merchantRepo)

	// Handlers
	branchHandler := handler.NewBranchHandler(branchService)
	accountHandler := handler.NewAccountHandler(accountService)
	cardHandler := handler.NewCardHandler(cardService)
	merchantHandler := handler.NewMerchantHandler(merchantService)
	orderHandler := handler.NewOrderHandler(orderService)
	checkoutHandler := handler.NewCheckoutHandler(orderService)
	paymentHandler := handler.NewPaymentHandler(authorizationService)
	settlementHandler := handler.NewSettlementHandler(settlementService)

	r := router.New(
		accountHandler,
		cardHandler,
		branchHandler,
		merchantHandler,
		orderHandler,
		checkoutHandler,
		paymentHandler,
		settlementHandler,
	)

	startSettlementScheduler(settlementService)

	log.Printf("starting server on :%s", cfg.AppPort)
	r.Run(":" + cfg.AppPort)
}
