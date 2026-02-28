package entities

import (
	"github.com/google/uuid"
)

type TransactionStatus string

const (
	TransactionStatusPending   TransactionStatus = "pending"
	TransactionStatusConfirmed TransactionStatus = "confirmed"
	TransactionStatusFailed    TransactionStatus = "failed"
)

type TransactionType string

const (
	TransactionTypeDeposit    TransactionType = "deposit"
	TransactionTypeWithdrawal TransactionType = "withdrawal"
)

type Transaction struct {
	ID             uuid.UUID
	UserID         uuid.UUID
	Amount         int64
	Currency       string
	Destination    string
	IdempotencyKey string
	Type           TransactionType
	Status         TransactionStatus
}

func NewWithdrawal() Transaction {
	return Transaction{
		ID:     uuid.New(),
		Type:   TransactionTypeWithdrawal,
		Status: TransactionStatusPending,
	}
}
