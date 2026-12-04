package service

import (
	"errors"
	"testing"

	"banking-wallet-api-v2/internal/model"
	"banking-wallet-api-v2/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type walletRepoFake struct {
	createErr  error
	created    *model.Account
	depositErr error
}

func (f *walletRepoFake) CreateAccount(a *model.Account) error { f.created = a; return f.createErr }
func (f *walletRepoFake) GetAccount(id string) (*model.Account, error) {
	return &model.Account{ID: id}, nil
}
func (f *walletRepoFake) Deposit(id string, amount int64) error        { return f.depositErr }
func (f *walletRepoFake) Withdraw(id string, amount int64) error       { return nil }
func (f *walletRepoFake) Transfer(from, to string, amount int64) error { return nil }
func (f *walletRepoFake) ListTransactions(id string, limit, offset int) ([]model.LedgerEntry, error) {
	return nil, nil
}

func TestCreateAccountRequiresOwnerAndNumber(t *testing.T) {
	svc := NewWalletService(&walletRepoFake{})
	_, err := svc.CreateAccount("", "123456")
	require.Error(t, err)
}
func TestCreateAccountGeneratesUUID(t *testing.T) {
	fake := &walletRepoFake{}
	svc := NewWalletService(fake)
	account, err := svc.CreateAccount("Alice", "123456")
	require.NoError(t, err)
	assert.NotEmpty(t, account.ID)
	assert.Equal(t, "Alice", fake.created.OwnerName)
}
func TestDepositRejectsNonPositiveAmount(t *testing.T) {
	svc := NewWalletService(&walletRepoFake{})
	err := svc.Deposit("550e8400-e29b-41d4-a716-446655440000", 0)
	require.Error(t, err)
}
func TestDepositReturnsRepositoryError(t *testing.T) {
	fake := &walletRepoFake{depositErr: errors.New("database unavailable")}
	svc := NewWalletService(fake)
	err := svc.Deposit("550e8400-e29b-41d4-a716-446655440000", 100)
	assert.EqualError(t, err, "database unavailable")
}

var _ repository.WalletRepository = (*walletRepoFake)(nil)
