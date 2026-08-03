package service

import (
	"github.com/poorna-9/payment/internal/models"
	"github.com/poorna-9/payment/internal/repository"
)

type LedgerService struct {
	ledgerRepo *repository.LedgerRepository
}

func NewLedgerService(ledgerRepo *repository.LedgerRepository) *LedgerService {
	return &LedgerService{ledgerRepo: ledgerRepo}
}

func (s *LedgerService) GetAccountHistory(accountID string) ([]*models.LedgerEntry, error) {
	return s.ledgerRepo.GetEntriesByAccount(accountID)
}

func (s *LedgerService) GetUnsettledCredits(accountID string) ([]*models.LedgerEntry, error) {
	return s.ledgerRepo.GetUnsettledCredits(accountID)
}

func (s *LedgerService) MarkEntriesSettled(entryIDs []string, settlementID string) error {
	return s.ledgerRepo.MarkEntriesSettled(entryIDs, settlementID)
}
