package user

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
	g.GET("/profile", h.profile)
	g.PATCH("/username", h.updateUsername)
	g.DELETE("", h.delete)

	g.GET("/apiKey", h.listApiKeys)
	g.POST("/apiKey", h.saveApiKey)
	g.DELETE("/apiKey", h.deleteApiKey)
}

func (h *Handler) profile(c *echo.Context) error {
	username, savedApiKeyProviders, err := h.s.profile(c.Request().Context(), auth.UserID(c))

	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, profileResponse{Username: username, ApiKeyProviders: savedApiKeyProviders})
}

func (h *Handler) updateUsername(c *echo.Context) error {
	var req usernameRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	req.Username = strings.TrimSpace(req.Username)
	if err := c.Validate(&req); err != nil {
		return err
	}

	if err := h.s.updateUsername(c.Request().Context(), auth.UserID(c), req.Username); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, usernameResponse{Username: req.Username})
}

func (h *Handler) delete(c *echo.Context) error {
	if err := h.s.delete(c.Request().Context(), auth.UserID(c)); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) listApiKeys(c *echo.Context) error {
	// TODO: []apiKeyResponse
	return errNotImplemented
}

func (h *Handler) saveApiKey(c *echo.Context) error {
	var req saveApiKeyRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	if err := c.Validate(&req); err != nil {
		return err
	}

	err := h.s.saveApiKey(c.Request().Context(), auth.UserID(c), req.Provider, req.Value)
	if err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) deleteApiKey(c *echo.Context) error {
	var req deleteApiKeyRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	if err := c.Validate(&req); err != nil {
		return err
	}

	err := h.s.deleteApiKey(c.Request().Context(), auth.UserID(c), req.Provider)
	if err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}
