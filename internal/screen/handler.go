package screen

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/market-viewer/api-go/internal/apperr"
	"github.com/market-viewer/api-go/internal/auth"
	"github.com/market-viewer/api-go/internal/db"
	"github.com/market-viewer/api-go/internal/screen/kind"
)

var errInvalidJSON = apperr.BadRequest("Invalid JSON")

type Handler struct {
	s *Service
}

func NewHandler(s *Service) *Handler { return &Handler{s} }

func (h *Handler) Routes(g *echo.Group) {
	g.GET("", h.list)
	g.POST("", h.create)
	g.DELETE("", h.delete)
	g.PATCH("/order", h.reorder)
	g.PATCH("/:screenID", h.update)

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

func (h *Handler) update(c *echo.Context) error {
	deviceID, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return err
	}
	screenID, err := echo.PathParam[int64](c, "screenID")
	if err != nil {
		return err
	}

	// every screen has different fields, first decode only the screen type, then decode the concrete fields
	body, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return err
	}

	var head struct {
		ScreenType db.ScreenType `json:"screenType"`
	}
	if err := json.Unmarshal(body, &head); err != nil {
		return errInvalidJSON
	}

	k, ok := kind.Kinds[head.ScreenType]
	if !ok {
		return apperr.BadRequest("screenType is invalid")
	}

	// parse the request body to the exact screen type struct
	req := k.NewUpdateRequest()
	if err := json.Unmarshal(body, req); err != nil {
		return errInvalidJSON
	}
	if err := c.Validate(req); err != nil {
		return err
	}

	screen, err := h.s.update(c.Request().Context(), head.ScreenType, req, deviceID, auth.UserID(c), screenID)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, screen)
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
