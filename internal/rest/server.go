package rest

import (
	"log/slog"

	"github.com/labstack/echo/v5"
	"github.com/market-viewer/api-go/internal/auth"
	"github.com/market-viewer/api-go/internal/config"
	"github.com/market-viewer/api-go/internal/rest/middleware"
)

func New(cfg config.Config, authH *auth.Handler, logger *slog.Logger) *echo.Echo {
	e := echo.NewWithConfig(echo.Config{
		// converts custom errors from apperr (any HTTPStatusCoders) to a json with message, for other errors returns just internal server error
		HTTPErrorHandler: echo.DefaultHTTPErrorHandler(cfg.ShowErrorTrace),
		Logger:           logger,
	})

	// add request body validator (used in json refelct string)
	e.Validator = newRequestValidator()

	e.Pre(
		middleware.RequestLogger(),
	)

	// add route handlers
	registerRoutes(e, authH)

	return e
}
