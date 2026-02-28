package balances

import (
	"errors"
	"log/slog"
	"net/http"

	"transaction-service/internal/application"

	"github.com/labstack/echo/v4"
)

func (h *Handlers) AddBalance(c echo.Context) error {
	ctx := c.Request().Context()

	var request AddBalanceRequest
	if err := c.Bind(&request); err != nil {
		h.log.ErrorContext(ctx, "error binding request", slog.String("error", err.Error()))
		return echo.NewHTTPError(http.StatusBadRequest, "invalid request body")
	}

	if err := c.Validate(request); err != nil {
		h.log.ErrorContext(ctx, "error validating request", slog.String("error", err.Error()))
		return echo.NewHTTPError(http.StatusBadRequest, "validation failed")
	}

	newBalance, err := h.app.AddBalance(ctx, request.UserID, request.Currency, request.Amount)
	if err != nil {
		if errors.Is(err, application.ErrInvalidAmount) {
			return echo.NewHTTPError(http.StatusBadRequest, "amount must be greater than 0")
		}
		h.log.ErrorContext(ctx, "error adding balance", slog.String("error", err.Error()))
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	return c.JSON(http.StatusOK, AddBalanceResponse{
		UserID:  request.UserID,
		Success: true,
		Balance: newBalance,
	})
}
