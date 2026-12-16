package auth

import (
	"github.com/labstack/echo/v5"
)

// handler constructor
type Handler struct {
	s *Service
}

func NewHandler(s *Service) *Handler { return &Handler{s} }

// fields needs to be exported because c.Bind wouldnt see them otherwise
type registerRequest struct {
	Username       string `json:"username" validate:"required,min=3,max=50"`
	Password       string `json:"password" validate:"required,min=5,max=256"`
	PasswordRepeat string `json:"passwordRepeat" validate:"required,eqfield=Password"`
}

type registerResponse struct {
	Message       string   `json:"message"`
	RecoveryCodes []string `json:"recoveryCodes"`
}

func (h *Handler) Routes(g *echo.Group) {
	g.POST("/register", h.register)
	g.POST("/login", h.login)
}

func (h *Handler) register(c *echo.Context) error {
	var req registerRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	if err := c.Validate(&req); err != nil {
		return err
	}

	ctx := c.Request().Context()

	recoveryCodes, err := h.s.register(ctx, req.Username, req.Password)

	if err != nil {
		return err
	}

	return c.JSON(200, registerResponse{Message: "user registered", RecoveryCodes: recoveryCodes})
}

func (h *Handler) login(c *echo.Context) error {
	// if h.q.ExistsUserByUsername(c.Body)
	return c.String(200, "register")
}
