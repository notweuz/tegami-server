package user

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

type UpdateData struct {
	Username *string
}

type Query struct {
	Search string
	Limit  int
	Offset int
}

type Repository interface {
	GetAll(ctx context.Context, query Query) ([]User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	GetByUsername(ctx context.Context, username string) (*User, error)
	Create(ctx context.Context, users ...*User) error
	Update(ctx context.Context, pr UpdateData, users ...*User) error
}

type service struct {
	repository Repository
}

func NewService(repository Repository) *service {
	return &service{
		repository: repository,
	}
}

func (s *service) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	user, err := s.repository.GetByID(ctx, id)
	if err != nil {
		log.Error().Err(err).Str("id", id.String()).Msg("user service get by id")
		return nil, fmt.Errorf("user service get by id: %w", err)
	}
	log.Debug().Str("id", id.String()).Msg("user service get by id found user")
	return user, nil
}

func (s *service) GetByUsername(ctx context.Context, username string) (*User, error) {
	user, err := s.repository.GetByUsername(ctx, username)
	if err != nil {
		log.Error().Err(err).Str("username", username).Msg("user service get by username")
		return nil, fmt.Errorf("user service get by username: %w", err)
	}
	log.Debug().Str("id", user.ID.String()).Msg("user service get by username found user")
	return user, nil
}

func (s *service) Create(ctx context.Context, users ...*User) error {
	if err := s.repository.Create(ctx, users...); err != nil {
		log.Error().Err(err).Msg("create users failed")
		return fmt.Errorf("user service create: %w", err)
	}
	log.Debug().Int("amount", len(users)).Msg("user service successfully created user(s)")
	return nil
}

func (s *service) Update(ctx context.Context, id uuid.UUID, pr UpdateData) (*User, error) {
	user, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("user service update me: %w", err)
	}
	if err := s.repository.Update(ctx, pr, user); err != nil {
		return nil, fmt.Errorf("user service update me: %w", err)
	}
	log.Debug().Str("user_id", id.String()).Interface("changes", pr)
	return user, nil
}

func (s *service) GetAll(ctx context.Context, query Query) ([]User, error) {
	if query.Limit < 1 || query.Limit > 20 {
		query.Limit = 20
	}
	if query.Offset < 0 {
		query.Offset = 0
	}

	users, err := s.repository.GetAll(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("user service get all: %w", err)
	}
	log.Debug().Int("amount", len(users)).Msg("user service successfully retrieved user(s)")
	return users, nil
}
