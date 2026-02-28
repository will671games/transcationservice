package transactions

import (
	"errors"
	"log/slog"
	"net/http"

	"transaction-service/internal/application"
	"transaction-service/internal/entities"

	"github.com/labstack/echo/v4"
	slogctx "github.com/veqryn/slog-context"
)

func (h *Handlers) CreateWithdrawal(c echo.Context) error {
	ctx := c.Request().Context()
	logger := h.log

	var request CreateTransactionRequest
	if err := c.Bind(&request); err != nil {
		logger.ErrorContext(ctx, "error binding request", slog.String("error", err.Error()))
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	ctx = slogctx.Append(ctx, slog.String("user_id", request.UserID.String()))
	ctx = slogctx.Append(ctx, slog.String("idempotency_key", request.IdempotencyKey))

	if err := c.Validate(request); err != nil {
		logger.ErrorContext(ctx, "error validating request", slog.String("error", err.Error()))
		return echo.NewHTTPError(http.StatusBadRequest, "validation failed")
	}

	transaction := entities.NewWithdrawal()
	transaction = FillTransactionFromRequest(transaction, request)

	result, err := h.app.CreateWithdrawal(ctx, transaction)

	if err != nil {
		if errors.Is(err, application.ErrIdempotentRequest) {
			return c.JSON(http.StatusOK, entityToResponse(result))
		}
		if errors.Is(err, application.ErrInvalidAmount) {
			return echo.NewHTTPError(http.StatusBadRequest, "amount must be greater than 0")
		}
		if errors.Is(err, application.ErrInsufficientBalance) {
			return echo.NewHTTPError(http.StatusConflict, "insufficient balance")
		}
		if errors.Is(err, application.ErrIdempotencyConflict) {
			return echo.NewHTTPError(http.StatusUnprocessableEntity, "idempotency key exists with different payload")
		}
		logger.ErrorContext(ctx, "error creating transaction", slog.String("error", err.Error()))
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	return c.JSON(http.StatusCreated, entityToResponse(result))
}
