package transactions

import (
	"transaction-service/internal/entities"

	"github.com/google/uuid"
)

type CreateTransactionRequest struct {
	UserID         uuid.UUID `json:"user_id" validate:"required"`
	Amount         int64     `json:"amount" validate:"required,gt=0"`
	Currency       string    `json:"currency" validate:"required,eq=USDT"`
	Destination    string    `json:"destination" validate:"required"`
	IdempotencyKey string    `json:"idempotency_key" validate:"required"`
}

type TransactionResponse struct {
	ID             uuid.UUID `json:"id"`
	UserID         uuid.UUID `json:"user_id"`
	Amount         int64     `json:"amount"`
	Currency       string    `json:"currency"`
	Destination    string    `json:"destination"`
	IdempotencyKey string    `json:"idempotency_key"`
	Type           string    `json:"type"`
	Status         string    `json:"status"`
}

func FillTransactionFromRequest(transaction entities.Transaction, request CreateTransactionRequest) entities.Transaction {
	transaction.UserID = request.UserID
	transaction.Amount = request.Amount
	transaction.Currency = request.Currency
	transaction.Destination = request.Destination
	transaction.IdempotencyKey = request.IdempotencyKey

	return transaction
}

func entityToResponse(entity entities.Transaction) TransactionResponse {
	return TransactionResponse{
		ID:             entity.ID,
		UserID:         entity.UserID,
		Amount:         entity.Amount,
		Currency:       entity.Currency,
		Destination:    entity.Destination,
		IdempotencyKey: entity.IdempotencyKey,
		Type:           string(entity.Type),
		Status:         string(entity.Status),
	}
}
