package rest

import (
	"github.com/labstack/echo/v5"
	"github.com/market-viewer/api-go/internal/auth"
)

func registerRoutes(e *echo.Echo, authH *auth.Handler) {
	authH.Routes(e.Group("/auth"))

	// ping check
	e.GET("/ping", func(e *echo.Context) error {
		return e.JSON(200, "pong")
	})
}
