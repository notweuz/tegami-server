package message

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

func (r *repository) GetByID(ctx context.Context, id uuid.UUID) (*Message, error) {
	var message Message
	if err := r.db.WithContext(ctx).First(&message, id).Error; err != nil {
		return nil, fmt.Errorf("get message by id %s: %w", id, mapError(err))
	}
	return &message, nil
}

func (r *repository) GetByChatID(ctx context.Context, chatID uuid.UUID, query Query) ([]Message, error) {
	var messages []Message
	db := r.db.WithContext(ctx).
		Joins("JOIN members ON members.id = messages.member_id").
		Where("members.chat_id = ?", chatID).
		Order("messages.created_at DESC").
		Limit(query.Limit).
		Offset(query.Offset)

	if query.MemberID != uuid.Nil {
		db = db.Where("messages.member_id = ?", query.MemberID)
	}
	if query.Content != "" {
		db = db.Where("messages.content ILIKE ?", "%"+query.Content+"%")
	}

	err := db.Find(&messages).Error
	if err != nil {
		return nil, fmt.Errorf("get messages by chat id %s: %w", chatID, mapError(err))
	}

	return messages, nil
}

func mapError(err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ErrMessageNotFound
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return ErrMessageAlreadyExist
	default:
		return err
	}
}
