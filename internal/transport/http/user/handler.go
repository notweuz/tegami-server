package user

import (
	"context"
	"errors"
	"net/http"

	"github.com/notweuz/tegami-server/internal/errs"
	"github.com/notweuz/tegami-server/internal/modules/user"
	"github.com/notweuz/tegami-server/internal/transport/http/middleware"
	"github.com/notweuz/tegami-server/internal/util"
	"github.com/notweuz/tegami-server/internal/validator"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

var (
	ErrBadRequest   = errs.New(errs.BadRequest, "BAD_REQUEST", "Bad request", nil)
	ErrUnauthorized = errs.New(errs.Unauthenticated, "UNAUTHORIZED", "Unauthorized", nil)
)

type Service interface {
	GetAll(ctx context.Context, query user.Query) ([]user.User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*user.User, error)
	GetByUsername(ctx context.Context, username string) (*user.User, error)
	Create(ctx context.Context, users ...*user.User) error
	Update(ctx context.Context, id uuid.UUID, pr user.UpdateData) (*user.User, error)
}

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{
		svc: svc,
	}
}

// GetByID
//
//	@Summary		Get the user by ID
//	@Description	Returns the user by their ID.
//	@Tags			user
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		string				true	"User ID"
//	@Success		200	{object}	User				"OK"
//	@Failure		400	{object}	failure.Response	"No ID provided"
//	@Failure		401	{object}	failure.Response	"Unauthorized"
//	@Failure		404	{object}	failure.Response	"User not found"
//	@Failure		500	{object}	failure.Response	"Internal Server Error"
//	@Router			/users/{id} [get]
func (h *Handler) GetByID(c *gin.Context) {
	var path UserID
	if err := c.ShouldBindUri(&path); err != nil {
		_ = c.Error(validator.FromBindError(err))
		return
	}

	user, err := h.svc.GetByID(c.Request.Context(), path.ID)
	if err != nil {
		_ = c.Error(parseError(err))
		return
	}

	c.JSON(http.StatusOK, ToHTTP(*user))
}

// GetMe
//
//	@Summary		Get current user
//	@Description	Returns the user using current session token from header
//	@Tags			user
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	User				"OK"
//	@Failure		400	{object}	failure.Response	"No ID provided"
//	@Failure		401	{object}	failure.Response	"Unauthorized"
//	@Failure		404	{object}	failure.Response	"User not found"
//	@Failure		500	{object}	failure.Response	"Internal Server Error"
//	@Router			/users/me [get]
func (h *Handler) GetMe(c *gin.Context) {
	userID, ok := middleware.GetIDFromContext(c)

	if !ok {
		_ = c.Error(ErrUnauthorized)
		return
	}

	user, err := h.svc.GetByID(c.Request.Context(), userID)
	if err != nil {
		_ = c.Error(parseError(err))
		return
	}

	c.JSON(http.StatusOK, ToHTTP(*user))
}

// UpdateMe
//
//	@Summary		Update current user
//	@Description	Partially updates the authenticated user. Omitted fields remain unchanged.
//	@Tags			user
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		PatchRequest		true	"User update data"
//	@Success		200		{object}	User				"OK"
//	@Failure		400		{object}	failure.Response	"Invalid request body"
//	@Failure		401		{object}	failure.Response	"Unauthorized"
//	@Failure		404		{object}	failure.Response	"User not found"
//	@Failure		409		{object}	failure.Response	"Username already exists"
//	@Failure		500		{object}	failure.Response	"Internal Server Error"
//	@Router			/users/me [patch]
func (h *Handler) UpdateMe(c *gin.Context) {
	var pr PatchRequest
	if err := c.ShouldBindJSON(&pr); err != nil {
		_ = c.Error(validator.FromBindError(err))
		return
	}

	userID, ok := middleware.GetIDFromContext(c)
	if !ok {
		_ = c.Error(ErrUnauthorized)
		return
	}

	user, err := h.svc.Update(c.Request.Context(), userID, pr.ToUpdateData())
	if err != nil {
		_ = c.Error(parseError(err))
		return
	}

	c.JSON(http.StatusOK, ToHTTP(*user))
}

// GetAll
//
//	@Summary		Get all users
//	@Description	Returns users with optional search and pagination.
//	@Tags			user
//	@Produce		json
//	@Security		BearerAuth
//	@Param			search	query		string				true	"Search by username"	minlength(3)	maxlength(20)
//	@Param			limit	query		int					false	"Limit"					default(20)		minimum(1)	maximum(100)
//	@Param			offset	query		int					false	"Offset"				default(0)		minimum(0)
//	@Success		200		{array}		User				"OK"
//	@Failure		400		{object}	failure.Response	"Invalid query parameters"
//	@Failure		401		{object}	failure.Response	"Unauthorized"
//	@Failure		500		{object}	failure.Response	"Internal Server Error"
//	@Router			/users [get]
func (h *Handler) GetAll(c *gin.Context) {
	var query GetAllRequest
	if err := c.ShouldBindQuery(&query); err != nil {
		_ = c.Error(validator.FromBindError(err))
		return
	}

	users, err := h.svc.GetAll(c.Request.Context(), query.ToModelQuery())
	if err != nil {
		_ = c.Error(parseError(err))
		return
	}

	c.JSON(http.StatusOK, util.MapToList(users, ToHTTP))
}

func parseError(err error) *errs.AppError {
	switch {
	case errors.Is(err, user.ErrUserNotFound):
		return errs.New(errs.NotFound, "USER_NOT_FOUND", "User with this id not found", err)
	case errors.Is(err, user.ErrUserAlreadyExist):
		return errs.New(errs.Conflict, "USER_ALREADY_EXIST", "User with same username already exist", err)
	default:
		return errs.New(errs.Internal, "INTERNAL_ERROR", "Internal server error", err)
	}
}
