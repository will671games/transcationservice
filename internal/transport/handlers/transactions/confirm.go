package transactions

import (
	"errors"
	"log/slog"
	"net/http"

	"transaction-service/internal/application"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	slogctx "github.com/veqryn/slog-context"
)

func (h *Handlers) ConfirmTransaction(c echo.Context) error {
	ctx := c.Request().Context()
	logger := h.log

	idParam := c.Param("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		logger.ErrorContext(ctx, "invalid transaction id", slog.String("id", idParam))
		return echo.NewHTTPError(http.StatusBadRequest, "invalid transaction id")
	}

	ctx = slogctx.Append(ctx, slog.String("transaction_id", id.String()))

	err = h.app.ConfirmTransaction(ctx, id)
	if err != nil {
		if errors.Is(err, application.ErrTransactionNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "transaction not found")
		}
		if errors.Is(err, application.ErrInvalidStatus) {
			return echo.NewHTTPError(http.StatusConflict, "transaction already confirmed or failed")
		}
		logger.ErrorContext(ctx, "error confirming transaction", slog.String("error", err.Error()))
		return echo.NewHTTPError(http.StatusInternalServerError, "internal server error")
	}

	return c.JSON(http.StatusOK, map[string]string{"status": "confirmed"})
}
