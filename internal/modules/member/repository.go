package member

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

func (r *repository) GetChatMember(ctx context.Context, chatID uuid.UUID, userID uuid.UUID) (*Member, error) {
	var member Member
	if err := r.db.WithContext(ctx).Where("chat_id = ? AND user_id = ?", chatID, userID).First(&member).Error; err != nil {
		return nil, fmt.Errorf("get %s chat member with user_id %s: %w", chatID, userID, parseError(err))
	}
	return &member, nil
}

func parseError(err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ErrMemberNotFound
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return ErrMemberAlreadyExist
	default:
		return err
	}
}
