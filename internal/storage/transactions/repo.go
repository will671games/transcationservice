package transactions

import (
	"context"
	"errors"
	"fmt"

	"transaction-service/internal/entities"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrInsufficientBalance = errors.New("insufficient balance")
	ErrInvalidStatus       = errors.New("invalid transaction status")
)

type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo {
	return &Repo{db: db}
}

func (r *Repo) GetByID(ctx context.Context, id uuid.UUID) (entities.Transaction, error) {
	var dto TransactionDTO
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&dto).Error
	if err != nil {
		return entities.Transaction{}, fmt.Errorf("db.First error: %w", err)
	}
	return ToEntity(dto), nil
}

func (r *Repo) GetByIdempotencyKey(ctx context.Context, key string) (entities.Transaction, string, error) {
	var dto TransactionDTO
	err := r.db.WithContext(ctx).Where("idempotency_key = ?", key).First(&dto).Error
	if err != nil {
		return entities.Transaction{}, "", fmt.Errorf("db.First error: %w", err)
	}
	return ToEntity(dto), dto.PayloadHash, nil
}

func (r *Repo) CreateWithBalanceDeduct(ctx context.Context, transaction entities.Transaction, payloadHash string) (entities.Transaction, error) {
	var result entities.Transaction

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(
			`UPDATE balances SET amount = amount - ?, updated_at = NOW() 
			 WHERE user_id = ? AND currency = ? AND amount >= ?`,
			transaction.Amount, transaction.UserID, transaction.Currency, transaction.Amount,
		)
		if res.Error != nil {
			return fmt.Errorf("deduct balance error: %w", res.Error)
		}
		if res.RowsAffected == 0 {
			return ErrInsufficientBalance
		}

		dto := FromEntity(transaction, payloadHash)
		if err := tx.Create(&dto).Error; err != nil {
			return fmt.Errorf("db.Create error: %w", err)
		}

		result = ToEntity(dto)
		return nil
	})

	if err != nil {
		return entities.Transaction{}, err
	}

	return result, nil
}

func (r *Repo) Confirm(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var dto TransactionDTO
		err := tx.Where("id = ?", id).First(&dto).Error
		if err != nil {
			return fmt.Errorf("db.First error: %w", err)
		}

		if dto.Status != string(entities.TransactionStatusPending) {
			return ErrInvalidStatus
		}

		res := tx.Model(&TransactionDTO{}).
			Where("id = ?", id).
			Update("status", string(entities.TransactionStatusConfirmed))
		if res.Error != nil {
			return fmt.Errorf("db.Update error: %w", res.Error)
		}

		return nil
	})
}
