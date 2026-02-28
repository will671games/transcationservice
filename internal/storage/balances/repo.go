package balances

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repo struct {
	db *gorm.DB
}

func NewRepo(db *gorm.DB) *Repo {
	return &Repo{db: db}
}

func (r *Repo) AddBalance(ctx context.Context, userID uuid.UUID, currency string, amount int64) (int64, error) {
	dto := BalanceDTO{
		ID:       uuid.New(),
		UserID:   userID,
		Currency: currency,
		Amount:   amount,
	}
	err := r.db.WithContext(ctx).Exec(
		`INSERT INTO balances (id, user_id, currency, amount, updated_at) 
		 VALUES (?, ?, ?, ?, NOW()) 
		 ON CONFLICT (user_id, currency) DO UPDATE SET amount = balances.amount + EXCLUDED.amount, updated_at = NOW()`,
		dto.ID, dto.UserID, dto.Currency, dto.Amount,
	).Error
	if err != nil {
		return 0, fmt.Errorf("db.Exec error: %w", err)
	}

	var newBalance int64
	err = r.db.WithContext(ctx).
		Raw(`SELECT amount FROM balances WHERE user_id = ? AND currency = ?`, userID, currency).
		Scan(&newBalance).Error
	if err != nil {
		return 0, fmt.Errorf("db.Raw error: %w", err)
	}

	return newBalance, nil
}

func (r *Repo) GetBalance(ctx context.Context, userID uuid.UUID, currency string) (int64, error) {
	var amount int64
	err := r.db.WithContext(ctx).
		Raw(`SELECT COALESCE(amount, 0) FROM balances WHERE user_id = ? AND currency = ?`, userID, currency).
		Scan(&amount).Error
	if err != nil {
		return 0, fmt.Errorf("db.Raw error: %w", err)
	}
	return amount, nil
}
