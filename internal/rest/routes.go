package rest

import (
	"github.com/labstack/echo/v5"
)

func registerRoutes(e *echo.Echo, d Deps) {
	d.AuthH.Routes(e.Group("/auth"))

	// ping check
	e.GET("/ping", func(e *echo.Context) error {
		return e.JSON(200, "pong")
	}, d.AuthMW)
}
