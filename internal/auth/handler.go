package auth

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
)

// handler constructor
type Handler struct {
	s *Service
}

func NewHandler(s *Service) *Handler { return &Handler{s} }

func (h *Handler) Routes(g *echo.Group) {
	g.POST("/register", h.register)
	g.POST("/login", h.login)
	g.POST("/refresh", h.refresh)
	g.POST("/recover", h.recover)
}

func (h *Handler) register(c *echo.Context) error {
	var req registerRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	req.Username = strings.TrimSpace(req.Username)

	if err := c.Validate(&req); err != nil {
		return err
	}

	ctx := c.Request().Context()

	recoveryCodes, err := h.s.register(ctx, req.Username, req.Password)

	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, registerResponse{Message: "user registered", RecoveryCodes: recoveryCodes})
}

func (h *Handler) login(c *echo.Context) error {
	var req loginRequest

	if err := c.Bind(&req); err != nil {
		return err
	}

	req.Username = strings.TrimSpace(req.Username)

	if err := c.Validate(&req); err != nil {
		return err
	}

	ctx := c.Request().Context()

	token, refreshToken, err := h.s.login(ctx, req.Username, req.Password)

	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, tokensReponse{Token: token, RefreshToken: refreshToken})
}

func (h *Handler) refresh(c *echo.Context) error {
	var req refreshRequest

	if err := c.Bind(&req); err != nil {
		return err
	}

	if err := c.Validate(&req); err != nil {
		return err
	}

	ctx := c.Request().Context()

	token, refreshToken, err := h.s.refresh(ctx, req.RefreshToken)

	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, tokensReponse{token, refreshToken})
}

func (h *Handler) recover(c *echo.Context) error {
	var req recoverRequest

	if err := c.Bind(&req); err != nil {
		return err
	}

	req.Username = strings.TrimSpace(req.Username)

	if err := c.Validate(&req); err != nil {
		return err
	}

	ctx := c.Request().Context()

	if err := h.s.recover(ctx, req.Username, req.RecoverCode, req.NewPassword); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, messageResponse{Message: "Password updated successfully"})
}
