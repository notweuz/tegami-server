package chat

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *repository {
	return &repository{db: db}
}

func (r *repository) GetByID(ctx context.Context, id uuid.UUID) (*Chat, error) {
	var chat Chat
	if err := r.db.WithContext(ctx).First(&chat, id).Error; err != nil {
		return nil, fmt.Errorf("get chat by id %s: %w", id, parseError(err))
	}
	return &chat, nil
}

func (r *repository) GetByUserID(ctx context.Context, userID uuid.UUID, query Query) ([]Chat, error) {
	var chats []Chat
	db := r.db.WithContext(ctx).
		Joins("JOIN members ON members.chat_id = chats.id").
		Where("members.user_id = ?", userID).
		Order("chats.last_message_at DESC NULLS LAST").
		Limit(query.Limit).
		Offset(query.Offset)

	if query.Name != "" {
		db = db.Where("chats.name ILIKE ?", "%"+query.Name+"%")
	}

	err := db.Find(&chats).Error
	if err != nil {
		return nil, fmt.Errorf("get chats by user id %s: %w", userID, parseError(err))
	}

	return chats, nil
}

func (r *repository) GetByMessageID(ctx context.Context, messageID uuid.UUID) (*Chat, error) {
	var chat Chat
	if err := r.db.WithContext(ctx).
		Joins("JOIN members ON members.chat_id = chats.id").
		Joins("JOIN messages ON messages.member_id = members.id").
		Where("messages.id = ?", messageID).
		First(&chat).Error; err != nil {
		return nil, fmt.Errorf("get chat by message id %s: %w", messageID, parseError(err))
	}
	return &chat, nil
}

func parseError(err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ErrChatNotFound
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return ErrChatAlreadyExist
	default:
		return err
	}
}
