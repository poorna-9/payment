package service

import (
	"fmt"
	"time"

	"github.com/poorna-9/payment/internal/models"
	"github.com/poorna-9/payment/internal/repository"
	"gorm.io/gorm"
)

const ExternalPayoutAccountID = "acc_external_payouts"

type SettlementService struct {
	db             *gorm.DB
	settlementRepo *repository.SettlementRepository
	ledgerService  *LedgerService
	merchantRepo   *repository.MerchantRepository
}

func NewSettlementService(
	db *gorm.DB,
	settlementRepo *repository.SettlementRepository,
	ledgerService *LedgerService,
	merchantRepo *repository.MerchantRepository,
) *SettlementService {
	return &SettlementService{db, settlementRepo, ledgerService, merchantRepo}
}

func (s *SettlementService) SettleMerchant(merchantID string, periodStart, periodEnd time.Time) (*models.Settlement, error) {
	merchant, err := s.merchantRepo.GetMerchantByID(merchantID)
	if err != nil {
		return nil, fmt.Errorf("merchant not found: %w", err)
	}

	unsettled, err := s.ledgerService.GetUnsettledCredits(merchant.ClearingAccountID)
	if err != nil {
		return nil, fmt.Errorf("fetch unsettled entries: %w", err)
	}
	if len(unsettled) == 0 {
		return nil, fmt.Errorf("nothing to settle for merchant %s", merchantID)
	}

	var totalCents int64
	entryIDs := make([]string, 0, len(unsettled))
	for _, e := range unsettled {
		totalCents += e.AmountCents
		entryIDs = append(entryIDs, e.ID)
	}

	settlement := &models.Settlement{
		ID:          "settle_" + randomHex(8),
		MerchantID:  merchant.ID,
		AmountCents: totalCents,
		PeriodStart: periodStart,
		PeriodEnd:   periodEnd,
		Status:      models.SettlementPending,
		CreatedAt:   time.Now(),
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(settlement).Error; err != nil {
			return err
		}

		if err := tx.Model(&models.Account{}).
			Where("id = ?", merchant.ClearingAccountID).
			Update("balance_cents", gorm.Expr("balance_cents - ?", totalCents)).Error; err != nil {
			return err
		}
		if err := tx.Model(&models.Account{}).
			Where("id = ?", ExternalPayoutAccountID).
			Update("balance_cents", gorm.Expr("balance_cents + ?", totalCents)).Error; err != nil {
			return err
		}

		payoutEntries := []*models.LedgerEntry{
			{ID: "ledg_" + randomHex(8), TransactionID: settlement.ID, AccountID: merchant.ClearingAccountID, Type: models.Debit, AmountCents: totalCents, CreatedAt: time.Now()},
			{ID: "ledg_" + randomHex(8), TransactionID: settlement.ID, AccountID: ExternalPayoutAccountID, Type: models.Credit, AmountCents: totalCents, CreatedAt: time.Now()},
		}
		if err := tx.Create(&payoutEntries).Error; err != nil {
			return err
		}

		if err := tx.Model(&models.LedgerEntry{}).
			Where("id IN ?", entryIDs).
			Update("settlement_id", settlement.ID).Error; err != nil {
			return err
		}

		now := time.Now()
		if err := tx.Model(&models.Settlement{}).
			Where("id = ?", settlement.ID).
			Updates(map[string]interface{}{"status": models.SettlementCompleted, "settled_at": now}).Error; err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("settle merchant: %w", err)
	}

	settlement.Status = models.SettlementCompleted
	return settlement, nil
}

func (s *SettlementService) RunWeeklySettlement() ([]*models.Settlement, []error) {
	merchants, err := s.merchantRepo.GetAllMerchants()
	if err != nil {
		return nil, []error{fmt.Errorf("fetch merchants: %w", err)}
	}

	periodEnd := time.Now()
	periodStart := periodEnd.AddDate(0, 0, -7)

	var completed []*models.Settlement
	var errs []error
	for _, m := range merchants {
		settlement, err := s.SettleMerchant(m.ID, periodStart, periodEnd)
		if err != nil {
			errs = append(errs, fmt.Errorf("merchant %s: %w", m.ID, err))
			continue
		}
		completed = append(completed, settlement)
	}
	return completed, errs
}

func (s *SettlementService) GetSettlementHistory(merchantID string) ([]*models.Settlement, error) {
	return s.settlementRepo.GetSettlementsByMerchant(merchantID)
}
