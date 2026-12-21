package chat

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*Chat, error)
	GetAllByUserID(ctx context.Context, userID uuid.UUID, query Query) ([]Chat, error)
}

type Query struct {
	Name   string
	Limit  int
	Offset int
}
