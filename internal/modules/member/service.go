package member

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

type Repository interface {
	GetChatMember(ctx context.Context, chatID uuid.UUID, userID uuid.UUID) (*Member, error)
}

type service struct {
	repository Repository
}

func NewService(repository Repository) *service {
	return &service{
		repository: repository,
	}
}

func (s *service) GetChatMember(ctx context.Context, chatID uuid.UUID, userID uuid.UUID) (*Member, error) {
	member, err := s.repository.GetChatMember(ctx, chatID, userID)
	if err != nil {
		log.Error().Str("chat_id", chatID.String()).Str("user_id", userID.String()).Err(err).Msg("member service get chat member")
		return nil, fmt.Errorf("member service get chat member: %w", err)
	}
	log.Debug().Str("chat_id", chatID.String()).Str("user_id", userID.String()).Msg("member service get chat member found member")
	return member, nil
}
