package application

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
)

func (a *Application) AddBalance(ctx context.Context, userID uuid.UUID, currency string, amount int64) (int64, error) {
	if amount <= 0 {
		return 0, ErrInvalidAmount
	}

	newBalance, err := a.balanceRepo.AddBalance(ctx, userID, currency, amount)
	if err != nil {
		return 0, err
	}

	a.log.InfoContext(ctx, "Balance added",
		slog.String("user_id", userID.String()),
		slog.String("currency", currency),
		slog.Int64("amount", amount),
		slog.Int64("new_balance", newBalance),
	)

	return newBalance, nil
}
