package application

import (
	"log/slog"

	"transaction-service/internal/storage/balances"
	"transaction-service/internal/storage/transactions"

	"go.uber.org/fx"
)

const moduleName = "application"

var Module = fx.Module(
	moduleName,
	fx.Provide(
		New,
	),
	fx.Decorate(
		func(log *slog.Logger) *slog.Logger {
			return log.With("module", moduleName)
		},
	),
)

type Application struct {
	log             *slog.Logger
	transactionRepo *transactions.Repo
	balanceRepo     *balances.Repo
}

func New(
	log *slog.Logger,
	transactionRepo *transactions.Repo,
	balanceRepo *balances.Repo,
) *Application {
	return &Application{
		log:             log,
		transactionRepo: transactionRepo,
		balanceRepo:     balanceRepo,
	}
}
