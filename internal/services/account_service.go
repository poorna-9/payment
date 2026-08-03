package service

import (
	"errors"
	"fmt"

	"github.com/poorna-9/payment/internal/models"
	"github.com/poorna-9/payment/internal/repository"

	"github.com/google/uuid"
)

const MinOpeningBalance = 1000.0

type AccountService struct {
	repo *repository.AccountRepository
}

func NewAccountService(repo *repository.AccountRepository) *AccountService {
	return &AccountService{repo: repo}
}

func (s *AccountService) CreateAccount(ownerName, branchID string, openingBalance int64) error {
	if ownerName == "" {
		return errors.New("owner name cannot be empty")
	}
	if openingBalance < MinOpeningBalance {
		return fmt.Errorf("opening balance must be at least %f", MinOpeningBalance)
	}
	account := &models.Account{
		ID:           "acc" + uuid.NewString(),
		OwnerName:    ownerName,
		BranchID:     branchID,
		BalanceCents: openingBalance,
	}
	return s.repo.CreateAccount(account)
}

func (s *AccountService) GetAccountByID(accountID string) (*models.Account, error) {
	return s.repo.GetAccountByID(accountID)
}

func (s *AccountService) UpdateAccount(ownerName, branchID string, accountID string) error {
	account, err := s.repo.GetAccountByID(accountID)
	if err != nil {
		return err
	}
	account.OwnerName = ownerName
	account.BranchID = branchID
	return s.repo.UpdateAccount(account)
}

func (s *AccountService) DeleteAccount(accountID string) error {
	return s.repo.DeleteAccount(accountID)
}

func (s *AccountService) GetAccountsByBranch(branchID string) ([]*models.Account, error) {
	return s.repo.GetAccountsByBranch(branchID)
}

func (s *AccountService) UpdateAccountBalance(accountID string, amountCents int64, entryType models.EntryType) error {
	if _, err := s.repo.GetAccountByID(accountID); err != nil {
		return err
	}
	return s.repo.UpdateAccountBalance(accountID, amountCents, entryType)
}

func (s *AccountService) GetAccountBalance(accountID string) (int64, error) {
	account, err := s.repo.GetAccountByID(accountID)
	if err != nil {
		return 0, err
	}
	return account.BalanceCents, nil
}
