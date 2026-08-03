package repository

import (
	"github.com/poorna-9/payment/internal/models"

	"gorm.io/gorm"
)

type MerchantRepository struct {
	db *gorm.DB
}

func NewMerchantRepository(db *gorm.DB) *MerchantRepository {
	return &MerchantRepository{db: db}
}

func (r *MerchantRepository) CreateMerchant(m *models.Merchant) error {
	return r.db.Create(m).Error
}

func (r *MerchantRepository) GetMerchantByAPIKey(apiKey string) (*models.Merchant, error) {
	var m models.Merchant
	if err := r.db.Where("api_key = ?", apiKey).First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *MerchantRepository) GetMerchantByID(merchatID string) (*models.Merchant, error) {
	var m models.Merchant
	if err := r.db.Where("id = ?", merchatID).First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *MerchantRepository) GetAllMerchants() ([]*models.Merchant, error) {
	var merchants []*models.Merchant
	err := r.db.Find(&merchants).Error
	if err != nil {
		return nil, err
	}
	return merchants, nil
}
