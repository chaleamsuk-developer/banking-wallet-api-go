package service

import (
	"errors"
	"strings"

	"banking-wallet-api-v2/internal/model"
	"banking-wallet-api-v2/internal/repository"
	"github.com/google/uuid"
)

type WalletService struct{ repo repository.WalletRepository }

func NewWalletService(repo repository.WalletRepository) *WalletService {
	return &WalletService{repo: repo}
}

func (s *WalletService) CreateAccount(owner, number string) (*model.Account, error) {
	owner, number = strings.TrimSpace(owner), strings.TrimSpace(number)
	if owner == "" || number == "" {
		return nil, errors.New("owner_name and account_number are required")
	}
	account := &model.Account{ID: uuid.NewString(), OwnerName: owner, AccountNumber: number}
	if err := s.repo.CreateAccount(account); err != nil {
		return nil, err
	}
	return account, nil
}
func (s *WalletService) GetAccount(id string) (*model.Account, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, errors.New("invalid account id")
	}
	return s.repo.GetAccount(id)
}
func (s *WalletService) Deposit(id string, amount int64) error {
	if _, err := uuid.Parse(id); err != nil {
		return errors.New("invalid account id")
	}
	if amount <= 0 {
		return errors.New("amount_cents must be greater than zero")
	}
	return s.repo.Deposit(id, amount)
}
func (s *WalletService) Withdraw(id string, amount int64) error {
	if _, err := uuid.Parse(id); err != nil {
		return errors.New("invalid account id")
	}
	if amount <= 0 {
		return errors.New("amount_cents must be greater than zero")
	}
	return s.repo.Withdraw(id, amount)
}
func (s *WalletService) Transfer(fromID, toID string, amount int64) error {
	if _, err := uuid.Parse(fromID); err != nil {
		return errors.New("invalid source account id")
	}
	if _, err := uuid.Parse(toID); err != nil {
		return errors.New("invalid destination account id")
	}
	if amount <= 0 {
		return errors.New("amount_cents must be greater than zero")
	}
	if fromID == toID {
		return errors.New("source and destination accounts must be different")
	}
	return s.repo.Transfer(fromID, toID, amount)
}
func (s *WalletService) ListTransactions(id string, limit, offset int) ([]model.LedgerEntry, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, errors.New("invalid account id")
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.ListTransactions(id, limit, offset)
}
