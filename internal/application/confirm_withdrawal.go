package application

import (
	"context"
	"errors"
	"log/slog"

	"transaction-service/internal/storage/transactions"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func (a *Application) ConfirmTransaction(ctx context.Context, id uuid.UUID) error {
	err := a.transactionRepo.Confirm(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrTransactionNotFound
		}
		if errors.Is(err, transactions.ErrInvalidStatus) {
			return ErrInvalidStatus
		}
		return err
	}

	a.log.InfoContext(ctx, "Transaction confirmed", slog.String("transaction_id", id.String()))
	return nil
}
