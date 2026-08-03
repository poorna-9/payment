package repository

import (
	"github.com/poorna-9/payment/internal/models"
	"gorm.io/gorm"
)

type LedgerRepository struct {
	db *gorm.DB
}

func NewLedgerRepository(db *gorm.DB) *LedgerRepository {
	return &LedgerRepository{db: db}
}

func (r *LedgerRepository) GetEntriesByAccount(accountID string) ([]*models.LedgerEntry, error) {
	var entries []*models.LedgerEntry
	err := r.db.Where("account_id = ?", accountID).Order("created_at asc").Find(&entries).Error
	if err != nil {
		return nil, err
	}
	return entries, nil
}

func (r *LedgerRepository) GetUnsettledCredits(accountID string) ([]*models.LedgerEntry, error) {
	var entries []*models.LedgerEntry
	err := r.db.
		Where("account_id = ? AND type = ? AND settlement_id IS NULL", accountID, models.Credit).
		Find(&entries).Error
	if err != nil {
		return nil, err
	}
	return entries, nil
}

func (r *LedgerRepository) MarkEntriesSettled(entryIDs []string, settlementID string) error {
	return r.db.Model(&models.LedgerEntry{}).
		Where("id IN ?", entryIDs).
		Update("settlement_id", settlementID).Error
}
