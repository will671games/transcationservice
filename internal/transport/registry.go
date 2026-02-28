package transport

import (
	"log/slog"

	"transaction-service/internal/transport/handlers/balances"
	"transaction-service/internal/transport/handlers/transactions"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	slogctx "github.com/veqryn/slog-context"
)

type Handlers struct {
	logger       *slog.Logger
	transactions *transactions.Handlers
	balances     *balances.Handlers
}

func NewHandlers(
	logger *slog.Logger,
	transactionsHandlers *transactions.Handlers,
	balancesHandlers *balances.Handlers,
) *Handlers {
	return &Handlers{
		logger:       logger,
		transactions: transactionsHandlers,
		balances:     balancesHandlers,
	}
}

func (h *Handlers) Registry(e *echo.Echo) {
	e.Use(middleware.Recover())

	e.Use(middleware.RequestIDWithConfig(middleware.RequestIDConfig{
		RequestIDHandler: func(context echo.Context, s string) {
			ctx := context.Request().Context()
			ctx = slogctx.Prepend(ctx, slog.String("request_id", s))
			context.SetRequest(context.Request().WithContext(ctx))
		},
	}))

	e.Use(
		middleware.RequestLoggerWithConfig(
			middleware.RequestLoggerConfig{
				LogError:     true,
				LogURI:       true,
				LogStatus:    true,
				LogMethod:    true,
				LogLatency:   true,
				LogRequestID: true,
				LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
					h.logger.InfoContext(c.Request().Context(), "Got request",
						"method", v.Method,
						"uri", v.URI,
						"status", v.Status,
						"error", v.Error,
						"latency", v.Latency,
						"request_id", v.RequestID,
					)
					return nil
				},
			},
		),
	)

	v1 := e.Group("/v1")

	withdrawalsGroup := v1.Group("/withdrawals")
	withdrawalsGroup.POST("", h.transactions.CreateWithdrawal)
	withdrawalsGroup.GET("/:id", h.transactions.GetTransaction)
	withdrawalsGroup.POST("/:id/confirm", h.transactions.ConfirmTransaction)

	balancesGroup := v1.Group("/balances")
	balancesGroup.POST("", h.balances.AddBalance)
}
