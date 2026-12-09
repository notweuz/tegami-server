package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/notweuz/tegami-server/internal/modules/user"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

type HashService interface {
	HashPassword(ctx context.Context, password string) (string, error)
	VerifyPassword(ctx context.Context, password, encodedHash string) (bool, error)
}

type JWTService interface {
	GenerateToken(ctx context.Context, userID uuid.UUID) (string, error)
	ParseToken(ctx context.Context, tokenString string) (uuid.UUID, error)
}

type UserService interface {
	GetByUsername(ctx context.Context, username string) (*user.User, error)
	Create(ctx context.Context, users ...*user.User) error
}

type service struct {
	hashService HashService
	jwtService  JWTService
	userService UserService
	dummyHash   string
}

func NewService(hashService HashService, jwtService JWTService, userService UserService) *service {
	dummyHash, err := hashService.HashPassword(context.Background(), "dummy-password")
	if err != nil {
		log.Error().Err(err).Msg("couldn't create dummy hash")
	}

	return &service{
		hashService: hashService,
		jwtService:  jwtService,
		userService: userService,
		dummyHash:   dummyHash,
	}
}

func (s *service) Register(ctx context.Context, req Credentials) (string, error) {
	encryptedPassword, err := s.hashService.HashPassword(ctx, req.Password)
	if err != nil {
		return "", fmt.Errorf("register: %w", err)
	}
	u := &user.User{Username: req.Username, Password: encryptedPassword}
	if err := s.userService.Create(ctx, u); err != nil {
		return "", fmt.Errorf("register: %w", err)
	}
	token, err := s.jwtService.GenerateToken(ctx, u.ID)
	if err != nil {
		return "", fmt.Errorf("register: %w", err)
	}
	return token, nil
}

func (s *service) Login(ctx context.Context, req Credentials) (string, error) {
	u, err := s.userService.GetByUsername(ctx, req.Username)

	if err != nil && !errors.Is(err, user.ErrUserNotFound) {
		return "", fmt.Errorf("login: %w", err)
	}

	hash := s.dummyHash
	userExists := err == nil && u != nil

	if userExists {
		hash = u.Password
	}

	valid, err := s.hashService.VerifyPassword(ctx, req.Password, hash)
	if err != nil {
		return "", fmt.Errorf("login: %w", err)
	}

	if !userExists || !valid {
		return "", ErrInvalidCredentials
	}

	token, err := s.jwtService.GenerateToken(ctx, u.ID)
	if err != nil {
		return "", fmt.Errorf("login: %w", err)
	}

	return token, nil
}

type Credentials struct {
	Username string
	Password string
}
