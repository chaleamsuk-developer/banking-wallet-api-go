package repository

import (
	"errors"
	"sort"

	"banking-wallet-api-v2/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrNotFound = errors.New("account not found")
var ErrInsufficientFunds = errors.New("insufficient funds")

type WalletRepository interface {
	CreateAccount(account *model.Account) error
	GetAccount(id string) (*model.Account, error)
	Deposit(id string, amount int64) error
	Withdraw(id string, amount int64) error
	Transfer(fromID, toID string, amount int64) error
	ListTransactions(accountID string, limit, offset int) ([]model.LedgerEntry, error)
}

type GormWalletRepository struct{ db *gorm.DB }

func NewWalletRepository(db *gorm.DB) *GormWalletRepository {
	return &GormWalletRepository{db: db}
}

func (r *GormWalletRepository) CreateAccount(account *model.Account) error {
	return r.db.Create(account).Error
}
func (r *GormWalletRepository) GetAccount(id string) (*model.Account, error) {
	var account model.Account
	if err := r.db.First(&account, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &account, nil
}

// Deposit updates the balance and inserts the ledger entry in one database transaction.
func (r *GormWalletRepository) Deposit(id string, amount int64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var account model.Account
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&account, "id = ?", id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}
		account.BalanceCents += amount
		if err := tx.Save(&account).Error; err != nil {
			return err
		}
		return tx.Create(&model.LedgerEntry{AccountID: id, EntryType: "DEPOSIT", AmountCents: amount, Description: "Cash deposit"}).Error
	})
}

// Withdraw locks the account row to prevent concurrent withdrawals from overspending the balance.
func (r *GormWalletRepository) Withdraw(id string, amount int64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var account model.Account
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&account, "id = ?", id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrNotFound
			}
			return err
		}
		if account.BalanceCents < amount {
			return ErrInsufficientFunds
		}
		account.BalanceCents -= amount
		if err := tx.Save(&account).Error; err != nil {
			return err
		}
		return tx.Create(&model.LedgerEntry{AccountID: id, EntryType: "WITHDRAW", AmountCents: amount, Description: "Cash withdrawal"}).Error
	})
}

// Transfer locks both accounts in a stable order and commits both balance changes and ledger rows atomically.
func (r *GormWalletRepository) Transfer(fromID, toID string, amount int64) error {
	if fromID == toID {
		return errors.New("source and destination accounts must be different")
	}
	return r.db.Transaction(func(tx *gorm.DB) error {
		ids := []string{fromID, toID}
		sort.Strings(ids)
		var accounts []model.Account
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id IN ?", ids).Order("id").Find(&accounts).Error; err != nil {
			return err
		}
		if len(accounts) != 2 {
			return ErrNotFound
		}
		byID := map[string]*model.Account{}
		for i := range accounts {
			byID[accounts[i].ID] = &accounts[i]
		}
		from, to := byID[fromID], byID[toID]
		if from.BalanceCents < amount {
			return ErrInsufficientFunds
		}
		from.BalanceCents -= amount
		to.BalanceCents += amount
		if err := tx.Save(from).Error; err != nil {
			return err
		}
		if err := tx.Save(to).Error; err != nil {
			return err
		}
		ref := model.LedgerEntry{ReferenceID: "", AccountID: fromID, EntryType: "TRANSFER_OUT", AmountCents: amount, Description: "Transfer to " + toID}
		if err := tx.Create(&ref).Error; err != nil {
			return err
		}
		return tx.Create(&model.LedgerEntry{ReferenceID: ref.ReferenceID, AccountID: toID, EntryType: "TRANSFER_IN", AmountCents: amount, Description: "Transfer from " + fromID}).Error
	})
}

func (r *GormWalletRepository) ListTransactions(accountID string, limit, offset int) ([]model.LedgerEntry, error) {
	var entries []model.LedgerEntry
	err := r.db.Where("account_id = ?", accountID).Order("created_at DESC").Limit(limit).Offset(offset).Find(&entries).Error
	return entries, err
}
