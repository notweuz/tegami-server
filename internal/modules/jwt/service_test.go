package jwt_test

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/notweuz/tegami-server/internal/config"
	jwtM "github.com/notweuz/tegami-server/internal/modules/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func signToken(t *testing.T, method jwt.SigningMethod, key any, claims jwt.Claims) string {
	token, err := jwt.NewWithClaims(method, claims).SignedString(key)
	require.NoError(t, err)
	return token
}

func validClaims(subject string) jwt.RegisteredClaims {
	now := time.Now()
	return jwt.RegisteredClaims{
		Subject:   subject,
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
		IssuedAt:  jwt.NewNumericDate(now),
	}
}

func loadConfig() *config.Config {
	return &config.Config{
		JWTSecret: "test",
	}
}

func Test_GenerateToken(t *testing.T) {
	svc := jwtM.NewService(loadConfig())

	randomUUID, _ := uuid.NewRandom()
	t.Run("Token generation", func(t *testing.T) {
		token, err := svc.GenerateToken(t.Context(), randomUUID)
		require.NoError(t, err)
		require.NotEmpty(t, token)
	})

	t.Run("Same UUID", func(t *testing.T) {
		token, err := svc.GenerateToken(t.Context(), randomUUID)
		uid, err := svc.ParseToken(t.Context(), token)
		require.NoError(t, err)
		require.Equal(t, randomUUID, uid)
	})

	t.Run("Valid Claims", func(t *testing.T) {
		token, err := svc.GenerateToken(t.Context(), randomUUID)
		claims := &jwtM.Claims{}
		_, _, err = jwt.NewParser().ParseUnverified(token, claims)
		require.NoError(t, err)
		assert.Equal(t, randomUUID.String(), claims.Subject)
		require.NotNil(t, claims.ExpiresAt)
		assert.WithinDuration(t, time.Now().Add(30*24*time.Hour), claims.ExpiresAt.Time, time.Minute)
	})
}

// TODO: Tests for ParseToken