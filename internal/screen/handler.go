package screen

import (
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
