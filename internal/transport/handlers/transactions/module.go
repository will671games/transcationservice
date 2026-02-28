package transactions

import (
	"log/slog"
	"transaction-service/internal/application"

	"go.uber.org/fx"
)

var Module = fx.Module(
	"handlers.transactions",
	fx.Provide(
		NewHandlers,
	),
)

type Handlers struct {
	log *slog.Logger
	app *application.Application
}

func NewHandlers(
	log *slog.Logger,
	app *application.Application,
) *Handlers {
	return &Handlers{
		log: log,
		app: app,
	}
}
