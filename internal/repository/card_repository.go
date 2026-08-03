package repository

import (
	"github.com/poorna-9/payment/internal/models"

	"gorm.io/gorm"
)

type CardRepository struct {
	db *gorm.DB
}

func NewCardRepository(db *gorm.DB) *CardRepository {
	return &CardRepository{db: db}
}

func (r *CardRepository) CreateCard(card *models.Card) error {
	return r.db.Create(card).Error
}

func (r *CardRepository) GetCardByNumber(cardNumber string) (*models.Card, error) {
	var card models.Card
	err := r.db.Where("number = ?", cardNumber).First(&card).Error
	if err != nil {
		return nil, err
	}
	return &card, nil
}

func (r *CardRepository) UpdateCardStatus(number string, status models.CardStatus) error {
	return r.db.Model(&models.Card{}).Where("number = ?", number).Update("status", status).Error
}

func (r *CardRepository) GetCardByAccountID(accountID string) ([]*models.Card, error) {
	var cards []*models.Card
	err := r.db.Where("account_id = ?", accountID).Find(&cards).Error
	if err != nil {
		return nil, err
	}
	return cards, nil
}

func (r *CardRepository) GetCardByID(cardID string) (*models.Card, error) {
	var card *models.Card
	err := r.db.Where("id = ?", cardID).First(&card).Error
	if err != nil {
		return nil, err
	}
	return card, nil
}
