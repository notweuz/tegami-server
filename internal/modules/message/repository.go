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

func (r *repository) GetByMemberID(ctx context.Context, memberID uuid.UUID, query Query) ([]Message, error) {
	var messages []Message
	err := r.db.WithContext(ctx).
		Order("created_at DESC").
		Limit(query.Limit).
		Offset(query.Offset).
		Where("member_id = ?", memberID).
		Find(&messages).Error
	if err != nil {
		return nil, fmt.Errorf("get messages by member id %s: %w", memberID, mapError(err))
	}
	return messages, nil
}

func (r *repository) GetByChatID(ctx context.Context, chatID uuid.UUID, query Query) ([]Message, error) {
	var messages []Message
	err := r.db.WithContext(ctx).
		Joins("JOIN members ON members.id = messages.member_id").
		Where("members.chat_id = ?", chatID).
		Order("messages.created_at DESC").
		Limit(query.Limit).
		Offset(query.Offset).
		Find(&messages).Error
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
