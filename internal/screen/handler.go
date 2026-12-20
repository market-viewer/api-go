package screen

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/market-viewer/api-go/internal/auth"
)

type Handler struct {
	s *Service
}

func NewHandler(s *Service) *Handler { return &Handler{s} }

func (h *Handler) Routes(g *echo.Group) {
	g.GET("", h.list)
	g.POST("", h.create)
	g.DELETE("", h.delete)
	g.PATCH("/order", h.reorder)

}

func (h *Handler) list(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return err
	}

	screens, err := h.s.list(c.Request().Context(), id, auth.UserID(c))
	if err != nil {
		return err
	}

	return c.JSON(200, screens)
}

func (h *Handler) create(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return err
	}

	var req createScreenRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	screen, err := h.s.create(c.Request().Context(), req.ScreenType, id, auth.UserID(c))

	if err != nil {
		return err
	}

	return c.JSON(201, createScreenResponse{ID: screen.ID, ScreenType: screen.Type, Position: screen.Position})
}

func (h *Handler) delete(c *echo.Context) error {
	deviceId, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return err
	}

	var req deleteScreenRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	err = h.s.delete(c.Request().Context(), deviceId, auth.UserID(c), req.ScreenIDs)
	if err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) reorder(c *echo.Context) error {
	deviceId, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return err
	}

	var req reorderScreensRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	err = h.s.reorder(c.Request().Context(), deviceId, auth.UserID(c), req.NewOrderIDs)
	if err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}
