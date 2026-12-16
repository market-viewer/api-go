package auth

import (
	"github.com/labstack/echo/v5"
	"github.com/market-viewer/api-go/internal/apperr"
	"github.com/market-viewer/api-go/internal/db"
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
		return apperr.BadRequest("")
	}

	if req.Password != req.PasswordRepeat {
		return apperr.BadRequest("Passwords do not match")
	}

	ctx := c.Request().Context()

	if exists, _ := h.s.q.ExistsUserByUsername(ctx, req.Username); exists {
		return apperr.BadRequest("User with the same username already exists")
	}

	createParams := db.CreateUserParams{Username: req.Username, Password: req.Password}
	u, err := h.s.q.CreateUser(ctx, createParams)

	if err != nil {
		return err
	}

	return c.JSON(200, u)
}

func (h *Handler) login(c *echo.Context) error {
	// if h.q.ExistsUserByUsername(c.Body)
	return c.String(200, "register")
}
