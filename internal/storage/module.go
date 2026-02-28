package storage

import (
	"context"
	"fmt"
	"log/slog"
	"transaction-service/internal/config"
	"transaction-service/internal/storage/balances"
	"transaction-service/internal/storage/transactions"

	"go.uber.org/fx"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const moduleName = "storage"

func migrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&transactions.TransactionDTO{},
		&balances.BalanceDTO{},
	)
}

var Module = fx.Module(
	moduleName,
	fx.Provide(
		NewDB,
		transactions.NewRepo,
		balances.NewRepo,
	),
	fx.Decorate(
		func(log *slog.Logger) *slog.Logger {
			return log.With("module", moduleName)
		},
	),
)

func NewDB(lc fx.Lifecycle, cfg config.DBConfig, log *slog.Logger) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Database, cfg.SSLMode)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get sql.DB: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.PoolMaxConns)

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if cfg.Migrate {
				log.InfoContext(ctx, "Running database migrations")
				if err := migrate(db); err != nil {
					return fmt.Errorf("failed to run migrations: %w", err)
				}
				log.InfoContext(ctx, "Database migrations completed")
			}
			return nil
		},
		OnStop: func(ctx context.Context) error {
			sqlDB, err := db.DB()
			if err != nil {
				return err
			}
			return sqlDB.Close()
		},
	})

	return db, nil
}
