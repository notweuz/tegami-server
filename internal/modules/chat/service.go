package chat

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

type Repository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*Chat, error)
	GetByUserID(ctx context.Context, userID uuid.UUID, query Query) ([]Chat, error)
	GetByMessageID(ctx context.Context, messageID uuid.UUID) (*Chat, error)
}

type Query struct {
	Name   string
	Limit  int
	Offset int
}

type service struct {
	repository Repository
}

func NewService(repository Repository) *service {
	return &service{
		repository: repository,
	}
}

func (s *service) GetByID(ctx context.Context, id uuid.UUID) (*Chat, error) {
	chat, err := s.repository.GetByID(ctx, id)
	if err != nil {
		log.Error().Str("id", id.String()).Err(err).Msg("chat service get by id")
		return nil, fmt.Errorf("chat service get by id: %w", err)
	}
	return chat, nil
}

func (s *service) GetByUserID(ctx context.Context, userID uuid.UUID, query Query) ([]Chat, error) {
	if query.Limit < 1 || query.Limit > 20 {
		query.Limit = 20
	}
	if query.Offset < 0 {
		query.Offset = 0
	}

	chats, err := s.repository.GetByUserID(ctx, userID, query)
	if err != nil {
		log.Error().Err(err).Str("user_id", userID.String()).Msg("chat service get by user id")
		return nil, fmt.Errorf("chat service get by user id: %w", err)
	}
	return chats, nil
}