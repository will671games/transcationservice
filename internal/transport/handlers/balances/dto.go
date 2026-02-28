package balances

import "github.com/google/uuid"

type AddBalanceRequest struct {
	UserID   uuid.UUID `json:"user_id" validate:"required"`
	Currency string    `json:"currency" validate:"required,eq=USDT"`
	Amount   int64     `json:"amount" validate:"required,gt=0"`
}

type AddBalanceResponse struct {
	UserID  uuid.UUID `json:"user_id"`
	Success bool      `json:"success"`
	Balance int64     `json:"balance"`
}
