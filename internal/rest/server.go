package rest

import (
	"log/slog"

	"github.com/labstack/echo/v5"
	echomiddleware "github.com/labstack/echo/v5/middleware"
	"github.com/market-viewer/api-go/internal/auth"
	"github.com/market-viewer/api-go/internal/config"
	"github.com/market-viewer/api-go/internal/device"
	"github.com/market-viewer/api-go/internal/rest/middleware"
	"github.com/market-viewer/api-go/internal/screen"
	"github.com/market-viewer/api-go/internal/user"
)

type Deps struct {
	//auth
	AuthMW echo.MiddlewareFunc
	AuthH  *auth.Handler
	// device
	DeviceH *device.Handler
	// screen
	ScreenH *screen.Handler
	// user
	UserH *user.Handler
}

func New(cfg config.Config, logger *slog.Logger, d Deps) *echo.Echo {
	e := echo.NewWithConfig(echo.Config{
		// converts custom errors from apperr (any HTTPStatusCoders) to a json with message, for other errors returns just internal server error
		HTTPErrorHandler: echo.DefaultHTTPErrorHandler(cfg.ShowErrorTrace),
		Logger:           logger,
	})

	// add request body validator (used in json reflect string)
	e.Validator = newRequestValidator()

	e.Pre(
		middleware.RequestLogger(),
	)
	e.Use(
		echomiddleware.Recover(),
	)

	// add route handlers
	registerRoutes(e, d)

	return e
}
