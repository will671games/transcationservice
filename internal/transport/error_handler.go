package transport

import (
	"github.com/labstack/echo/v4"
)

func CustomErrorHandler(err error, c echo.Context) {
	code := 500
	message := "Internal Server Error"

	if he, ok := err.(*echo.HTTPError); ok {
		code = he.Code
		if msg, ok := he.Message.(string); ok {
			message = msg
		}
	}

	if !c.Response().Committed {
		if c.Request().Method == "HEAD" {
			err = c.NoContent(code)
		} else {
			err = c.JSON(code, map[string]interface{}{
				"error": message,
			})
		}
		if err != nil {
			c.Logger().Error(err)
		}
	}
}
