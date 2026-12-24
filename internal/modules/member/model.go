package member

import (
	"time"

	"github.com/google/uuid"
)

type Member struct {
	ID uuid.UUID `gorm:"primaryKey;type:uuid;default:(-)"`

	UserID uuid.UUID
	ChatID uuid.UUID

	JoinedAt time.Time
}

func (Member) TableName() string {
	return "members"
}
