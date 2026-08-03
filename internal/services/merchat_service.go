package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/poorna-9/payment/internal/models"
	"github.com/poorna-9/payment/internal/repository"
)

type MerchantCredentials struct {
	MerchantID string `json:"merchant_id"`
	APIKey     string `json:"api_key"`
	SecretKey  string `json:"secret_key"`
}

type MerchantService struct {
	merchantRepo *repository.MerchantRepository
	accountRepo  *repository.AccountRepository
}

func NewMerchantService(merchantRepo *repository.MerchantRepository, accountRepo *repository.AccountRepository) *MerchantService {
	return &MerchantService{merchantRepo: merchantRepo, accountRepo: accountRepo}
}

func (s *MerchantService) RegisterMerchant(name, webhookURL string) (*MerchantCredentials, error) {
	if name == "" {
		return nil, errors.New("merchant name is required")
	}

	clearingAccount := &models.Account{
		ID:        "acc_clr_" + randomHex(8),
		OwnerName: name + " (clearing)",
	}
	if err := s.accountRepo.CreateAccount(clearingAccount); err != nil {
		return nil, fmt.Errorf("register merchant: create clearing account: %w", err)
	}

	apiKey := "pk_" + randomHex(16)
	secretKey := "sk_" + randomHex(32)

	merchant := &models.Merchant{
		ID:                "mer_" + randomHex(8),
		Name:              name,
		APIKey:            apiKey,
		SecretKey:         hashSecret(secretKey),
		ClearingAccountID: clearingAccount.ID,
		WebhookURL:        webhookURL,
	}
	if err := s.merchantRepo.CreateMerchant(merchant); err != nil {
		return nil, fmt.Errorf("register merchant: %w", err)
	}

	return &MerchantCredentials{MerchantID: merchant.ID, APIKey: apiKey, SecretKey: secretKey}, nil
}

func (s *MerchantService) GetMerchantByAPIKey(apiKey string) (*models.Merchant, error) {
	return s.merchantRepo.GetMerchantByAPIKey(apiKey)
}

func hashSecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

func randomHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}
