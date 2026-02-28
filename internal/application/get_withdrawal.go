package application

import (
	"context"
	"errors"

	"transaction-service/internal/entities"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func (a *Application) GetTransaction(ctx context.Context, id uuid.UUID) (entities.Transaction, error) {
	transaction, err := a.transactionRepo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return entities.Transaction{}, ErrTransactionNotFound
		}
		return entities.Transaction{}, err
	}
	return transaction, nil
}
