package middleware

import (
	"context"
	"fmt"
	"strings"
	"tegami-server/internal/errs"
	"tegami-server/internal/transport/http/auth"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

var (
	ErrTokenMissing = errs.New(errs.Unauthenticated, "TOKEN_MISSING", "authorization token is missing", nil)
	ErrTokenInvalid = errs.New(errs.Unauthenticated, "TOKEN_INVALID", "authorization token is invalid", nil)
)

const userIDKey = "user_id"

type JWTService interface {
	GenerateToken(ctx context.Context, userID uuid.UUID) (string, error)
	ParseToken(ctx context.Context, tokenString string) (uuid.UUID, error)
}

func Auth(jwtService JWTService) gin.HandlerFunc {
	return func(c *gin.Context) {
		log.Info().Msg("alo?")
		var header auth.BearerHeader
		if err := c.ShouldBindHeader(&header); err != nil {
			_ = c.Error(ErrTokenMissing.WithErr(err))
			c.Abort()
			return
		}

		scheme, token, ok := strings.Cut(header.Authorization, " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" {
			_ = c.Error(ErrTokenInvalid)
			c.Abort()
			return
		}

		userID, err := jwtService.ParseToken(c.Request.Context(), token)
		if err != nil {
			_ = c.Error(fmt.Errorf("auth middleware: %w", err))
			c.Abort()
			return
		}

		c.Set(userIDKey, userID)
	}
}

func GetIDFromContext(c *gin.Context) (uuid.UUID, bool) {
	user, ok := c.Get(userIDKey)
	if !ok {
		return uuid.Nil, false
	}
	return user.(uuid.UUID), true
}
