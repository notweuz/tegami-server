package user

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

func (r *repository) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	var user User
	if err := r.db.WithContext(ctx).First(&user, id).Error; err != nil {
		return nil, fmt.Errorf("get user by id %s: %w", id, mapError(err))
	}

	return &user, nil
}

func (r *repository) GetByUsername(ctx context.Context, username string) (*User, error) {
	var user User
	if err := r.db.WithContext(ctx).Where("username = ?", username).First(&user).Error; err != nil {
		return nil, fmt.Errorf("get user by username %s: %w", username, mapError(err))
	}

	return &user, nil
}

func (r *repository) Create(ctx context.Context, users ...*User) error {
	if len(users) == 0 {
		return nil
	}

	if err := r.db.WithContext(ctx).Create(&users).Error; err != nil {
		return fmt.Errorf("create users: %w", mapError(err))
	}

	return nil
}

func (r *repository) Update(ctx context.Context, ud UpdateData, users ...*User) error {
	if len(users) == 0 {
		return nil
	}

	if ud.Username == nil {
		return nil
	}

	ids := make([]uuid.UUID, 0, len(users))
	for _, user := range users {
		ids = append(ids, user.ID)
	}

	result := r.db.WithContext(ctx).
		Model(&User{}).
		Where("id IN ?", ids).
		Updates(ud)

	if err := result.Error; err != nil {
		return fmt.Errorf("update users: %w", mapError(err))
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("update users: %w", ErrUserNotFound)
	}

	return nil
}

func (r *repository) GetAll(ctx context.Context, query Query) ([]*User, error) {
	var users []*User

	db := r.db.WithContext(ctx).Model(&User{})

	if query.Search != "" {
		db = db.Where("username ILIKE ?", "%"+query.Search+"%")
	}

	err := db.
		Order("id ASC").
		Limit(query.Limit).
		Offset(query.Offset).
		Find(&users).Error

	if err != nil {
		return nil, fmt.Errorf("get users: %w", mapError(err))
	}

	return users, nil
}

func mapError(err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ErrUserNotFound
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return ErrUserAlreadyExist
	default:
		return err
	}
}
