package application_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"sync/atomic"
	"testing"

	"transaction-service/internal/application"
	"transaction-service/internal/entities"
	"transaction-service/internal/storage/balances"
	"transaction-service/internal/storage/transactions"

	"github.com/google/uuid"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupTestDB(t *testing.T) *gorm.DB {
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		dsn = "host=localhost port=5432 user=postgres password=postgres dbname=transactions_test sslmode=disable"
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Skipf("Skipping test: cannot connect to database: %v", err)
	}

	err = db.AutoMigrate(&transactions.TransactionDTO{}, &balances.BalanceDTO{})
	if err != nil {
		t.Fatalf("Failed to migrate: %v", err)
	}

	db.Exec("TRUNCATE TABLE transactions, balances RESTART IDENTITY CASCADE")

	return db
}

func setupApp(t *testing.T, db *gorm.DB) *application.Application {
	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	transactionRepo := transactions.NewRepo(db)
	balanceRepo := balances.NewRepo(db)
	return application.New(log, transactionRepo, balanceRepo)
}

func addBalance(t *testing.T, db *gorm.DB, userID uuid.UUID, currency string, amount int64) {
	err := db.Exec(
		`INSERT INTO balances (id, user_id, currency, amount, updated_at) 
		 VALUES (?, ?, ?, ?, NOW()) 
		 ON CONFLICT (user_id, currency) DO UPDATE SET amount = ?`,
		uuid.New(), userID, currency, amount, amount,
	).Error
	if err != nil {
		t.Fatalf("Failed to add balance: %v", err)
	}
}

func getBalance(t *testing.T, db *gorm.DB, userID uuid.UUID, currency string) int64 {
	var amount int64
	err := db.Raw(`SELECT amount FROM balances WHERE user_id = ? AND currency = ?`, userID, currency).Scan(&amount).Error
	if err != nil {
		return 0
	}
	return amount
}

func createTransactionEntity(userID uuid.UUID, amount int64, currency, destination, idempotencyKey string) entities.Transaction {
	tx := entities.NewWithdrawal()
	tx.UserID = userID
	tx.Amount = amount
	tx.Currency = currency
	tx.Destination = destination
	tx.IdempotencyKey = idempotencyKey
	return tx
}

func TestCreateTransaction_Success(t *testing.T) {
	db := setupTestDB(t)
	app := setupApp(t, db)
	ctx := context.Background()

	userID := uuid.New()
	addBalance(t, db, userID, "USDT", 1000)

	transaction := createTransactionEntity(userID, 100, "USDT", "TRC20:test-address", uuid.New().String())

	result, err := app.CreateWithdrawal(ctx, transaction)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}
	if result.ID == uuid.Nil {
		t.Error("Expected transaction ID to be set")
	}
	if result.Amount != transaction.Amount {
		t.Errorf("Expected amount %d, got %d", transaction.Amount, result.Amount)
	}
	if result.Status != "pending" {
		t.Errorf("Expected status 'pending', got '%s'", result.Status)
	}

	balance := getBalance(t, db, userID, "USDT")
	if balance != 900 {
		t.Errorf("Expected balance 900 (deducted on create), got %d", balance)
	}
}

func TestCreateTransaction_InsufficientBalance(t *testing.T) {
	db := setupTestDB(t)
	app := setupApp(t, db)
	ctx := context.Background()

	userID := uuid.New()
	addBalance(t, db, userID, "USDT", 50)

	transaction := createTransactionEntity(userID, 100, "USDT", "TRC20:test-address", uuid.New().String())

	_, err := app.CreateWithdrawal(ctx, transaction)

	if err == nil {
		t.Fatal("Expected error, got nil")
	}
	if err != application.ErrInsufficientBalance {
		t.Errorf("Expected ErrInsufficientBalance, got: %v", err)
	}

	balance := getBalance(t, db, userID, "USDT")
	if balance != 50 {
		t.Errorf("Expected balance to remain 50, got %d", balance)
	}
}

func TestCreateTransaction_Idempotency_SamePayload(t *testing.T) {
	db := setupTestDB(t)
	app := setupApp(t, db)
	ctx := context.Background()

	userID := uuid.New()
	addBalance(t, db, userID, "USDT", 1000)

	idempotencyKey := uuid.New().String()
	transaction := createTransactionEntity(userID, 100, "USDT", "TRC20:test-address", idempotencyKey)

	result1, err := app.CreateWithdrawal(ctx, transaction)
	if err != nil {
		t.Fatalf("First request failed: %v", err)
	}

	transaction2 := createTransactionEntity(userID, 100, "USDT", "TRC20:test-address", idempotencyKey)
	result2, err := app.CreateWithdrawal(ctx, transaction2)
	if !errors.Is(err, application.ErrIdempotentRequest) {
		t.Fatalf("Expected ErrIdempotentRequest, got: %v", err)
	}
	if result1.ID != result2.ID {
		t.Errorf("Expected same transaction ID, got %s and %s", result1.ID, result2.ID)
	}

	balance := getBalance(t, db, userID, "USDT")
	if balance != 900 {
		t.Errorf("Expected balance 900 (single deduction), got %d", balance)
	}
}

func TestCreateTransaction_Idempotency_DifferentPayload(t *testing.T) {
	db := setupTestDB(t)
	app := setupApp(t, db)
	ctx := context.Background()

	userID := uuid.New()
	addBalance(t, db, userID, "USDT", 1000)

	idempotencyKey := uuid.New().String()

	transaction1 := createTransactionEntity(userID, 100, "USDT", "TRC20:test-address-1", idempotencyKey)
	_, err := app.CreateWithdrawal(ctx, transaction1)
	if err != nil {
		t.Fatalf("First request failed: %v", err)
	}

	transaction2 := createTransactionEntity(userID, 200, "USDT", "TRC20:test-address-1", idempotencyKey)
	_, err = app.CreateWithdrawal(ctx, transaction2)

	if err == nil {
		t.Fatal("Expected error, got nil")
	}
	if err != application.ErrIdempotencyConflict {
		t.Errorf("Expected ErrIdempotencyConflict, got: %v", err)
	}
}

func TestCreateTransaction_Concurrent(t *testing.T) {
	db := setupTestDB(t)
	app := setupApp(t, db)
	ctx := context.Background()

	userID := uuid.New()
	initialBalance := int64(500)
	addBalance(t, db, userID, "USDT", initialBalance)

	numRequests := 10
	amountPerRequest := int64(100)

	var wg sync.WaitGroup
	var successCount int32
	var insufficientCount int32

	for i := 0; i < numRequests; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()

			transaction := createTransactionEntity(
				userID,
				amountPerRequest,
				"USDT",
				fmt.Sprintf("TRC20:address-%d", idx),
				uuid.New().String(),
			)

			_, err := app.CreateWithdrawal(ctx, transaction)
			if err == nil {
				atomic.AddInt32(&successCount, 1)
			} else if err == application.ErrInsufficientBalance {
				atomic.AddInt32(&insufficientCount, 1)
			}
		}(i)
	}

	wg.Wait()

	expectedSuccess := int32(initialBalance / amountPerRequest)
	if successCount != expectedSuccess {
		t.Errorf("Expected %d successful transactions, got %d", expectedSuccess, successCount)
	}

	expectedInsufficient := int32(numRequests) - expectedSuccess
	if insufficientCount != expectedInsufficient {
		t.Errorf("Expected %d insufficient balance errors, got %d", expectedInsufficient, insufficientCount)
	}

	balance := getBalance(t, db, userID, "USDT")
	if balance != 0 {
		t.Errorf("Expected balance 0, got %d", balance)
	}

	var count int64
	db.Model(&transactions.TransactionDTO{}).Where("user_id = ?", userID).Count(&count)
	if count != int64(expectedSuccess) {
		t.Errorf("Expected %d transactions in DB, got %d", expectedSuccess, count)
	}
}

func TestCreateTransaction_InvalidAmount(t *testing.T) {
	db := setupTestDB(t)
	app := setupApp(t, db)
	ctx := context.Background()

	userID := uuid.New()
	addBalance(t, db, userID, "USDT", 1000)

	testCases := []struct {
		name   string
		amount int64
	}{
		{"zero amount", 0},
		{"negative amount", -100},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			transaction := createTransactionEntity(userID, tc.amount, "USDT", "TRC20:test-address", uuid.New().String())

			_, err := app.CreateWithdrawal(ctx, transaction)

			if err == nil {
				t.Fatal("Expected error, got nil")
			}
			if err != application.ErrInvalidAmount {
				t.Errorf("Expected ErrInvalidAmount, got: %v", err)
			}
		})
	}
}

func TestGetTransaction(t *testing.T) {
	db := setupTestDB(t)
	app := setupApp(t, db)
	ctx := context.Background()

	userID := uuid.New()
	addBalance(t, db, userID, "USDT", 1000)

	transaction := createTransactionEntity(userID, 100, "USDT", "TRC20:test-address", uuid.New().String())

	created, err := app.CreateWithdrawal(ctx, transaction)
	if err != nil {
		t.Fatalf("Failed to create transaction: %v", err)
	}

	result, err := app.GetTransaction(ctx, created.ID)
	if err != nil {
		t.Fatalf("Failed to get transaction: %v", err)
	}

	if result.ID != created.ID {
		t.Errorf("Expected ID %s, got %s", created.ID, result.ID)
	}
	if result.Amount != created.Amount {
		t.Errorf("Expected amount %d, got %d", created.Amount, result.Amount)
	}
}

func TestGetTransaction_NotFound(t *testing.T) {
	db := setupTestDB(t)
	app := setupApp(t, db)
	ctx := context.Background()

	_, err := app.GetTransaction(ctx, uuid.New())

	if err == nil {
		t.Fatal("Expected error, got nil")
	}
	if err != application.ErrTransactionNotFound {
		t.Errorf("Expected ErrTransactionNotFound, got: %v", err)
	}
}

func TestConfirmTransaction(t *testing.T) {
	db := setupTestDB(t)
	app := setupApp(t, db)
	ctx := context.Background()

	userID := uuid.New()
	addBalance(t, db, userID, "USDT", 1000)

	transaction := createTransactionEntity(userID, 100, "USDT", "TRC20:test-address", uuid.New().String())

	created, err := app.CreateWithdrawal(ctx, transaction)
	if err != nil {
		t.Fatalf("Failed to create transaction: %v", err)
	}

	balanceAfterCreate := getBalance(t, db, userID, "USDT")
	if balanceAfterCreate != 900 {
		t.Errorf("Expected balance 900 after create (deducted), got %d", balanceAfterCreate)
	}

	err = app.ConfirmTransaction(ctx, created.ID)
	if err != nil {
		t.Fatalf("Failed to confirm transaction: %v", err)
	}

	result, _ := app.GetTransaction(ctx, created.ID)
	if result.Status != "confirmed" {
		t.Errorf("Expected status 'confirmed', got '%s'", result.Status)
	}

	balanceAfterConfirm := getBalance(t, db, userID, "USDT")
	if balanceAfterConfirm != 900 {
		t.Errorf("Expected balance 900 after confirm (unchanged), got %d", balanceAfterConfirm)
	}
}

func BenchmarkCreateTransaction_Concurrent(b *testing.B) {
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		dsn = "host=localhost port=5432 user=postgres password=postgres dbname=transactions_test sslmode=disable"
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		b.Skipf("Skipping benchmark: cannot connect to database: %v", err)
	}

	db.AutoMigrate(&transactions.TransactionDTO{}, &balances.BalanceDTO{})

	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	transactionRepo := transactions.NewRepo(db)
	balanceRepo := balances.NewRepo(db)
	app := application.New(log, transactionRepo, balanceRepo)

	ctx := context.Background()

	b.ResetTimer()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			userID := uuid.New()
			db.Exec(
				`INSERT INTO balances (id, user_id, currency, amount, updated_at) VALUES (?, ?, ?, ?, NOW())`,
				uuid.New(), userID, "USDT", 10000,
			)

			transaction := createTransactionEntity(userID, 100, "USDT", "TRC20:bench-address", uuid.New().String())

			app.CreateWithdrawal(ctx, transaction)
		}
	})
}
