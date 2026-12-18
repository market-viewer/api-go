package auth

import (
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/market-viewer/api-go/internal/apperr"
)

const userIDkey = "userID"

func (s *Service) Middleware() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			tokenStr, ok := strings.CutPrefix(c.Request().Header.Get("Authorization"), "Bearer ")

			if !ok {
				return apperr.Unauthorized("Missing token")
			}

			userID, _, err := s.checkToken(c.Request().Context(), tokenStr, accessToken)

			if err != nil {
				return err
			}

			c.Set(userIDkey, userID)
			return next(c)
		}
	}
}

func UserID(c *echo.Context) int64 {
	id, _ := echo.ContextGet[int64](c, userIDkey)
	return id
}
