package auth

import (
	"context"
	"errors"
	"net/http"
	"tegami-server/internal/errs"
	"tegami-server/internal/modules/auth"
	"tegami-server/internal/modules/user"
	"tegami-server/internal/validator"

	"github.com/gin-gonic/gin"
)

type Service interface {
	Register(ctx context.Context, req auth.Credentials) (string, error)
	Login(ctx context.Context, req auth.Credentials) (string, error)
}

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{
		service: service,
	}
}

// Register
//
//	@Summary		Register a new user
//	@Description	Creates a new user and returns an authentication token.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		Credentials			true	"User credentials"
//	@Success		201		{object}	Response			"Created"
//	@Failure		400		{object}	failure.Response	"Invalid request body"
//	@Failure		409		{object}	failure.Response	"Username already exists"
//	@Failure		500		{object}	failure.Response	"Internal Server Error"
//	@Router			/auth/register [post]
func (h *Handler) Register(c *gin.Context) {
	var req Credentials
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(validator.FromBindError(err))
		return
	}
	token, err := h.service.Register(c.Request.Context(), auth.Credentials{
		Username: req.Username,
		Password: req.Password,
	})
	if err != nil {
		_ = c.Error(parseError(err))
		return
	}
	c.JSON(http.StatusCreated, NewResponse(token))
}

// Login
//
//	@Summary		Log in a user
//	@Description	Authenticates a user and returns an authentication token.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		Credentials			true	"User credentials"
//	@Success		200		{object}	Response			"OK"
//	@Failure		400		{object}	failure.Response	"Invalid request body"
//	@Failure		401		{object}	failure.Response	"Invalid credentials"
//	@Failure		500		{object}	failure.Response	"Internal Server Error"
//	@Router			/auth/login [post]
func (h *Handler) Login(c *gin.Context) {
	var req Credentials
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(validator.FromBindError(err))
		return
	}
	token, err := h.service.Login(c.Request.Context(), auth.Credentials{
		Username: req.Username,
		Password: req.Password,
	})
	if err != nil {
		_ = c.Error(parseError(err))
		return
	}
	c.JSON(http.StatusOK, NewResponse(token))
}

func parseError(err error) *errs.AppError {
	switch {
	case errors.Is(err, auth.ErrInvalidCredentials):
		return errs.New(
			errs.Unauthenticated,
			"INVALID_CREDENTIALS",
			"Invalid username or password",
			err)
	case errors.Is(err, user.ErrUserAlreadyExist):
		return errs.New(
			errs.Conflict,
			"USER_ALREADY_EXIST",
			"Username already exists",
			err)
	default:
		return errs.New(
			errs.Internal,
			"INTERNAL_ERROR",
			"Internal server error",
			err)
	}
}
