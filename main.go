package main

import (
	"log/slog"
	"os"
	"transaction-service/internal/application"
	"transaction-service/internal/config"
	"transaction-service/internal/storage"
	"transaction-service/internal/transport"
	"transaction-service/pkg/validator"

	"github.com/labstack/echo/v4"
	"go.uber.org/fx"
)

func main() {
	fx.New(CreateApp()).Run()
}

func NewLogger(globalConfig config.GlobalConfig) *slog.Logger {
	opts := &slog.HandlerOptions{
		Level: globalConfig.Level(),
	}

	var handler slog.Handler
	if globalConfig.Development {
		handler = slog.NewTextHandler(os.Stdout, opts)
	} else {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	}

	log := slog.New(handler)
	slog.SetDefault(log)
	return log
}

func CreateApp() fx.Option {
	return fx.Options(
		fx.Supply(),
		application.Module,
		transport.Module,
		storage.Module,
		fx.Provide(
			NewLogger,
			validator.New,
			config.NewConfigFromEnv[config.DBConfig],
			config.NewConfigFromEnv[config.GlobalConfig],
			config.NewConfigFromEnv[config.HttpConfig],
		),
		fx.Invoke(
			func(echo *echo.Echo) {},
		),
		fx.Invoke(
			func(*application.Application) {},
		),
	)
}
