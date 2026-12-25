package message

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/notweuz/tegami-server/internal/modules/chat"
	"github.com/notweuz/tegami-server/internal/modules/member"
	"github.com/rs/zerolog/log"
)

type Repository interface {
	Create(ctx context.Context, chatID uuid.UUID, create Create) (*Message, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Message, error)
	GetByChatID(ctx context.Context, chatID uuid.UUID, query Query) ([]Message, error)
}

type MemberService interface {
	GetChatMember(ctx context.Context, chatID uuid.UUID, userID uuid.UUID) (*member.Member, error)
}

type ChatService interface {
	GetByMessageID(ctx context.Context, messageID uuid.UUID) (*chat.Chat, error)
}

type Query struct {
	MemberID uuid.UUID
	Content  string
	Limit    int
	Offset   int
}

type Create struct {
	UserID  uuid.UUID
	Content string
}

type service struct {
	repository    Repository
	memberService MemberService
	chatService   ChatService
}

func NewService(repository Repository, memberService MemberService, chatService ChatService) *service {
	return &service{
		repository:    repository,
		memberService: memberService,
		chatService:   chatService,
	}
}

func (s *service) GetByID(ctx context.Context, id uuid.UUID) (*Message, error) {
	chat, err := s.chatService.GetByMessageID(ctx, id)
	if err != nil {
		log.Error().Str("id", id.String()).Err(err).Msg("message service get by id")
		return nil, fmt.Errorf("message service get by id: %w", err)
	}

	var userID uuid.UUID // TODO: fetch from ctx, also somehow do 403 error
	if _, err := s.memberService.GetChatMember(ctx, chat.ID, userID); err != nil {
		log.Error().Str("id", id.String()).Err(err).Msg("message service get by id")
		return nil, fmt.Errorf("message service get by id, %s is not a member of chat %s: %w", userID, chat.ID, err)
	}

	message, err := s.repository.GetByID(ctx, id)
	if err != nil {
		log.Error().Str("id", id.String()).Err(err).Msg("message service get by id")
		return nil, fmt.Errorf("message service get by id: %w", err)
	}
	log.Debug().Str("id", id.String()).Msg("message service get by id found message")
	return message, nil
}

func (s *service) GetByChatID(ctx context.Context, chatID uuid.UUID, query Query) ([]Message, error) {
	if query.Limit < 1 || query.Limit > 20 {
		query.Limit = 20
	}
	if query.Offset < 0 {
		query.Offset = 0
	}
	// TODO: check does user has access to chat

	messages, err := s.repository.GetByChatID(ctx, chatID, query)
	if err != nil {
		log.Error().Str("chat_id", chatID.String()).Err(err).Msg("message service get by chat id")
		return nil, fmt.Errorf("message service get by chat id: %w", err)
	}
	log.Debug().Str("chat_id", chatID.String()).Msg("message service get by chat id found messages")
	return messages, nil
}
