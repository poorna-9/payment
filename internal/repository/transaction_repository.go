package repository

import (
	"github.com/poorna-9/payment/internal/models"
	"gorm.io/gorm"
)

type TransactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) CreateTransaction(tx *models.Transaction) error {
	return r.db.Create(tx).Error
}

func (r *TransactionRepository) GetTransactionByID(id string) (*models.Transaction, error) {
	var tx models.Transaction
	if err := r.db.Where("id = ?", id).First(&tx).Error; err != nil {
		return nil, err
	}
	return &tx, nil
}

func (r *TransactionRepository) GetTransactionsByCard(cardNumber string) ([]*models.Transaction, error) {
	var txs []*models.Transaction
	if err := r.db.Where("card_number = ?", cardNumber).Order("created_at desc").Find(&txs).Error; err != nil {
		return nil, err
	}
	return txs, nil
}

func (r *TransactionRepository) GetTransactionsByMerchant(merchantID string) ([]*models.Transaction, error) {
	var txs []*models.Transaction
	if err := r.db.Where("merchant_id = ?", merchantID).Order("created_at desc").Find(&txs).Error; err != nil {
		return nil, err
	}
	return txs, nil
}
