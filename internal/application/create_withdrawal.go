package application

import (
	"context"
	"errors"
	"log/slog"

	"transaction-service/internal/entities"
	"transaction-service/internal/storage/transactions"

	"gorm.io/gorm"
)

func (a *Application) CreateWithdrawal(ctx context.Context, transaction entities.Transaction) (entities.Transaction, error) {
	if transaction.Amount <= 0 {
		return entities.Transaction{}, ErrInvalidAmount
	}

	payloadHash := transactions.ComputePayloadHash(transaction.UserID, transaction.Amount, transaction.Currency, transaction.Destination)

	existing, existingHash, err := a.transactionRepo.GetByIdempotencyKey(ctx, transaction.IdempotencyKey)
	if err == nil {
		if existingHash != payloadHash {
			return entities.Transaction{}, ErrIdempotencyConflict
		}
		return existing, ErrIdempotentRequest
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return entities.Transaction{}, err
	}

	result, err := a.transactionRepo.CreateWithBalanceDeduct(ctx, transaction, payloadHash)
	if err != nil {
		if errors.Is(err, transactions.ErrInsufficientBalance) {
			return entities.Transaction{}, ErrInsufficientBalance
		}
		return entities.Transaction{}, err
	}

	a.log.InfoContext(ctx, "Transaction created",
		slog.String("transaction_id", result.ID.String()),
		slog.String("user_id", transaction.UserID.String()),
		slog.Int64("amount", transaction.Amount),
		slog.String("currency", transaction.Currency),
		slog.String("status", string(result.Status)),
	)

	return result, nil
}
