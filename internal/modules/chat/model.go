package chat

import (
	"time"

	"github.com/google/uuid"
)

type Chat struct {
	ID   uuid.UUID `gorm:"primaryKey;type:uuid;default:(-)"`
	Name string

	LastMessageAt *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (Chat) TableName() string {
	return "messages"
}
