package rest

import (
	"github.com/labstack/echo/v5"
)

func registerRoutes(e *echo.Echo, d Deps) {
	d.AuthH.Routes(e.Group("/auth"))
	d.DeviceH.Routes(e.Group("/device", d.AuthMW))
	d.ScreenH.Routes(e.Group("/device/:id/screen", d.AuthMW))
	d.UserH.Routes(e.Group("/user", d.AuthMW))

	// ping check
	e.GET("/ping", func(e *echo.Context) error {
		return e.JSON(200, "pong")
	})
}
