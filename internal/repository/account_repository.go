package repository

import (
	"fmt"

	"github.com/poorna-9/payment/internal/models"

	"gorm.io/gorm"
)

type AccountRepository struct {
	db *gorm.DB
}

func NewAccountRepository(db *gorm.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

func (r *AccountRepository) CreateAccount(account *models.Account) error {
	return r.db.Create(account).Error
}

func (r *AccountRepository) GetAccountByID(accountID string) (*models.Account, error) {
	var account models.Account
	if err := r.db.Where("id = ?", accountID).First(&account).Error; err != nil {
		return nil, err
	}
	return &account, nil
}

func (r *AccountRepository) UpdateAccount(account *models.Account) error {
	return r.db.Save(account).Error
}

func (r *AccountRepository) DeleteAccount(accountID string) error {
	return r.db.Delete(&models.Account{}, "id = ?", accountID).Error
}

func (r *AccountRepository) GetAccountsByBranch(branchID string) ([]*models.Account, error) {
	var accounts []*models.Account
	if err := r.db.Where("branch_id = ?", branchID).Find(&accounts).Error; err != nil {
		return nil, err
	}
	return accounts, nil
}

func (r *AccountRepository) UpdateAccountBalance(accountID string, amountCents int64, entryType models.EntryType) error {
	var expr string
	switch entryType {
	case models.Debit:
		expr = "balance_cents - ?"
	case models.Credit:
		expr = "balance_cents + ?"
	default:
		return fmt.Errorf("unknown entry type: %s", entryType)
	}
	return r.db.Model(&models.Account{}).
		Where("id = ?", accountID).
		Update("balance_cents", gorm.Expr(expr, amountCents)).Error
}
