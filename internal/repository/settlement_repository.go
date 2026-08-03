package repository

import (
	"time"

	"github.com/poorna-9/payment/internal/models"
	"gorm.io/gorm"
)

type SettlementRepository struct {
	db *gorm.DB
}

func NewSettlementRepository(db *gorm.DB) *SettlementRepository {
	return &SettlementRepository{db: db}
}

func (r *SettlementRepository) CreateSettlement(s *models.Settlement) error {
	return r.db.Create(s).Error
}

func (r *SettlementRepository) UpdateSettlementStatus(id string, status models.SettlementStatus, settledAt *time.Time) error {
	return r.db.Model(&models.Settlement{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{"status": status, "settled_at": settledAt}).Error
}

func (r *SettlementRepository) GetSettlementByID(id string) (*models.Settlement, error) {
	var s models.Settlement
	if err := r.db.Where("id = ?", id).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *SettlementRepository) GetSettlementsByMerchant(merchantID string) ([]*models.Settlement, error) {
	var settlements []*models.Settlement
	err := r.db.Where("merchant_id = ?", merchantID).Order("created_at desc").Find(&settlements).Error
	if err != nil {
		return nil, err
	}
	return settlements, nil
}
