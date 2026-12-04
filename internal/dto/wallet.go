package dto

type CreateAccountRequest struct {
	OwnerName     string `json:"owner_name" validate:"required,min=2,max=120"`
	AccountNumber string `json:"account_number" validate:"required,min=6,max=32"`
}
type AmountRequest struct {
	AmountCents int64 `json:"amount_cents" validate:"gt=0"`
}
type TransferRequest struct {
	FromAccountID string `json:"from_account_id" validate:"required,uuid"`
	ToAccountID   string `json:"to_account_id" validate:"required,uuid"`
	AmountCents   int64  `json:"amount_cents" validate:"gt=0"`
}
