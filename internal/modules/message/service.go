package message

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*Message, error)
	GetByMemberID(ctx context.Context, memberID uuid.UUID, query Query) ([]Message, error)
	GetByChatID(ctx context.Context, chatID uuid.UUID, query Query) ([]Message, error)
}

type Query struct {
	Limit  int
	Offset int
}
