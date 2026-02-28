package transactions

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"transaction-service/internal/entities"

	"github.com/google/uuid"
)

type TransactionDTO struct {
	ID             uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	UserID         uuid.UUID `gorm:"type:uuid;not null;index"`
	Amount         int64     `gorm:"type:bigint;not null"`
	Currency       string    `gorm:"type:varchar(10);not null"`
	Destination    string    `gorm:"type:varchar(255);not null"`
	IdempotencyKey string    `gorm:"type:varchar(255);not null;uniqueIndex"`
	PayloadHash    string    `gorm:"type:varchar(64);not null"`
	Type           string    `gorm:"type:varchar(20);not null"`
	Status         string    `gorm:"type:varchar(20);not null;default:'pending'"`
}

func (TransactionDTO) TableName() string {
	return "transactions"
}

func FromEntity(entity entities.Transaction, payloadHash string) TransactionDTO {
	return TransactionDTO{
		ID:             entity.ID,
		UserID:         entity.UserID,
		Amount:         entity.Amount,
		Currency:       entity.Currency,
		Destination:    entity.Destination,
		IdempotencyKey: entity.IdempotencyKey,
		PayloadHash:    payloadHash,
		Type:           string(entity.Type),
		Status:         string(entity.Status),
	}
}

func ToEntity(dto TransactionDTO) entities.Transaction {
	return entities.Transaction{
		ID:             dto.ID,
		UserID:         dto.UserID,
		Amount:         dto.Amount,
		Currency:       dto.Currency,
		Destination:    dto.Destination,
		IdempotencyKey: dto.IdempotencyKey,
		Type:           entities.TransactionType(dto.Type),
		Status:         entities.TransactionStatus(dto.Status),
	}
}

func ComputePayloadHash(userID uuid.UUID, amount int64, currency, destination string) string {
	data := fmt.Sprintf("%s:%d:%s:%s", userID.String(), amount, currency, destination)
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}
