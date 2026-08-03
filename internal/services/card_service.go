package service

import (
	"crypto/rand"
	"errors"
	"fmt"

	"github.com/poorna-9/payment/internal/models"
	"github.com/poorna-9/payment/internal/repository"
)

const MinBalanceForCardCents = 10000
const MinBalanceForCardIssuanceCents = MinBalanceForCardCents

type CardService struct {
	repo        *repository.CardRepository
	accountRepo *repository.AccountRepository
}

func NewCardService(repo *repository.CardRepository, accountRepo *repository.AccountRepository) *CardService {
	return &CardService{repo: repo, accountRepo: accountRepo}
}

func randomDigits(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	out := make([]byte, n)
	for i, v := range b {
		out[i] = byte('0' + int(v)%10)
	}
	return string(out), nil
}

func (s *CardService) IssueCard(accountID string, network models.Network) (*models.Card, error) {
	account, err := s.accountRepo.GetAccountByID(accountID)
	if err != nil {
		return nil, fmt.Errorf("issue card: account not found: %w", err)
	}
	if account.BalanceCents < MinBalanceForCardIssuanceCents {
		return nil, fmt.Errorf("issue card: balance %d below minimum %d required",
			account.BalanceCents, MinBalanceForCardIssuanceCents)
	}

	suffix, err := randomDigits(15)
	if err != nil {
		return nil, fmt.Errorf("issue card: %w", err)
	}
	number := "9" + suffix
	cvv, err := randomDigits(3)
	if err != nil {
		return nil, fmt.Errorf("issue card: %w", err)
	}

	card := &models.Card{
		Number:      number,
		CVV:         cvv,
		ExpiryMonth: 12,
		ExpiryYear:  2030,
		AccountID:   accountID,
		Network:     network,
		Status:      models.CardActive,
	}
	if err = s.repo.CreateCard(card); err != nil {
		return nil, fmt.Errorf("issue card: %w", err)
	}
	return card, nil
}

func (s *CardService) GetCardByID(cardnumber string) (models.Card, error) {
	card, err := s.repo.GetCardByID(cardnumber)
	if err != nil {
		return models.Card{}, fmt.Errorf("get card by ID: %w", err)
	}
	return *card, nil
}

func (s *CardService) UpdateCardStatus(cardNumber string, status models.CardStatus) error {
	err := s.repo.UpdateCardStatus(cardNumber, status)
	if err != nil {
		return errors.New("update card status:" + err.Error())
	}
	return nil
}

func (s *CardService) GetCardByAccountID(accountID string) ([]*models.Card, error) {
	cards, err := s.repo.GetCardByAccountID(accountID)
	if err != nil {
		return nil, errors.New("get card by account ID:" + err.Error())
	}
	return cards, nil
}
