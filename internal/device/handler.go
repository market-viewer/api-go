package device

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
	"github.com/market-viewer/api-go/internal/auth"
)

type Handler struct {
	s *Service
}

func NewHandler(s *Service) *Handler { return &Handler{s} }

// all routes are behind the auth middleware (see rest/routes.go)
func (h *Handler) Routes(g *echo.Group) {
	g.GET("", h.list)
	g.POST("", h.create)
	g.GET("/:id", h.get)
	g.PATCH("/:id/name", h.rename)
	g.DELETE("/:id", h.delete)
}

func (h *Handler) list(c *echo.Context) error {
	devices, err := h.s.list(c.Request().Context(), auth.UserID(c))
	if err != nil {
		return err
	}

	// make the slice that is no nil
	out := make([]deviceResponse, len(devices))
	for i, d := range devices {
		out[i] = deviceResponse{ID: d.ID, Name: d.Name, ScreenCount: d.ScreenCount}
	}

	return c.JSON(http.StatusOK, out)
}

func (h *Handler) get(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return err
	}

	d, err := h.s.get(c.Request().Context(), id, auth.UserID(c))
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, deviceDetailResponse{Name: d.Name, Hash: d.DeviceHash.String()})
}

func (h *Handler) create(c *echo.Context) error {
	var req deviceNameRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	// trim before validating, so "  ab  " fails the min length
	req.Name = strings.TrimSpace(req.Name)
	if err := c.Validate(&req); err != nil {
		return err
	}

	d, err := h.s.create(c.Request().Context(), auth.UserID(c), req.Name)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, createDeviceResponse{DeviceID: d.ID, DeviceHash: d.DeviceHash})
}

func (h *Handler) rename(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return err
	}

	var req deviceNameRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	req.Name = strings.TrimSpace(req.Name)
	if err := c.Validate(&req); err != nil {
		return err
	}

	d, err := h.s.rename(c.Request().Context(), id, auth.UserID(c), req.Name)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, deviceNameResponse{Name: d.Name})
}

func (h *Handler) delete(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return err
	}

	if err := h.s.delete(c.Request().Context(), id, auth.UserID(c)); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}
