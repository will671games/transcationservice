package balances

import (
	"time"

	"github.com/google/uuid"
)

type BalanceDTO struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	UserID    uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_user_currency"`
	Currency  string    `gorm:"type:varchar(10);not null;uniqueIndex:idx_user_currency"`
	Amount    int64     `gorm:"type:bigint;not null;default:0"`
	UpdatedAt time.Time `gorm:"type:timestamp;not null;default:now()"`
}

func (BalanceDTO) TableName() string {
	return "balances"
}
